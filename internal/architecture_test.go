package internal_test

import (
	"bytes"
	"encoding/json"
	"os/exec"
	"regexp"
	"sort"
	"strings"
	"testing"
)

// listedPackage is the part of `go list -json` output the rules need.
type listedPackage struct {
	ImportPath string
	Imports    []string
}

func listPackages(t *testing.T) (module string, pkgs []listedPackage) {
	t.Helper()
	out, err := exec.Command("go", "list", "-m").Output()
	if err != nil {
		t.Skipf("go list -m unavailable: %v", err)
	}
	module = strings.TrimSpace(string(out))
	out, err = exec.Command("go", "list", "-json", module+"/internal/...", module+"/cmd/...").Output()
	if err != nil {
		t.Fatalf("go list: %v", err)
	}
	dec := json.NewDecoder(bytes.NewReader(out))
	for dec.More() {
		var p listedPackage
		if err := dec.Decode(&p); err != nil {
			t.Fatal(err)
		}
		pkgs = append(pkgs, p)
	}
	return module, pkgs
}

// moduleOf returns "<group>/<name>" for a path inside internal/modules, plus the remainder of the path.
func moduleOf(module, path string) (id, rest string, ok bool) {
	prefix := module + "/internal/modules/"
	if !strings.HasPrefix(path, prefix) {
		return "", "", false
	}
	parts := strings.SplitN(strings.TrimPrefix(path, prefix), "/", 3)
	if len(parts) < 2 {
		return "", "", false
	}
	if len(parts) == 3 {
		rest = parts[2]
	}
	return parts[0] + "/" + parts[1], rest, true
}

func within(rest, dir string) bool { return rest == dir || strings.HasPrefix(rest, dir+"/") }

// databaseBoundaryViolation reports forbidden direct infrastructure dependencies.
func databaseBoundaryViolation(module, pkg, imp string) bool {
	platform := module + "/internal/platform"
	application := module + "/internal/application"
	_, rest, inModule := moduleOf(module, pkg)
	protected := inModule && (within(rest, "domain") || within(rest, "port") || within(rest, "application"))
	protected = protected || within(pkg, application)
	inPlatform := within(pkg, platform+"/database")
	isPlatform := within(imp, platform)
	databaseFramework := imp == "database/sql" || strings.HasPrefix(imp, "database/sql/") ||
		strings.HasPrefix(imp, "gorm.io/") || strings.HasPrefix(imp, "github.com/jackc/pgx/") || imp == "github.com/jackc/pgx"
	return (protected && (isPlatform || databaseFramework)) || (inPlatform && within(imp, module+"/internal/modules"))
}

func TestDatabaseBoundaryViolation(t *testing.T) {
	const module = "example.com/project"
	for _, tc := range []struct {
		name, pkg, imp string
		want           bool
	}{
		{"domain cannot import platform", "/internal/modules/store/catalog/domain", "/internal/platform/database/postgres", true},
		{"port cannot import platform", "/internal/modules/store/catalog/port", "/internal/platform/database", true},
		{"module application cannot import platform", "/internal/modules/store/catalog/application", "/internal/platform/database", true},
		{"shared application cannot import platform", "/internal/application/ports/commerce", "/internal/platform/database", true},
		{"platform cannot import modules", "/internal/platform/database/postgres", "/internal/modules/store/catalog/api", true},
		{"repository may import platform", "/internal/modules/store/catalog/adapter/repository", "/internal/platform/database/postgres", false},
		{"composition may import platform", "/internal/adapters/app", "/internal/platform/database", false},
		{"platform may import shared contracts", "/internal/platform/database/postgres", "/internal/application/domain/commerce", false},
		{"similar path is not platform", "/internal/modules/store/catalog/domain", "/internal/platformish/database", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := databaseBoundaryViolation(module, module+tc.pkg, module+tc.imp); got != tc.want {
				t.Fatalf("got %v, want %v", got, tc.want)
			}
		})
	}
	for _, imp := range []string{"database/sql", "gorm.io/gorm", "github.com/jackc/pgx/v5/pgconn"} {
		if !databaseBoundaryViolation(module, module+"/internal/application/ports/commerce", imp) {
			t.Errorf("shared application must not import %s", imp)
		}
	}
}

// TestDependencyRules enforces the module boundaries on direct, non-test imports.
func TestDependencyRules(t *testing.T) {
	module, pkgs := listPackages(t)
	adapters := module + "/internal/adapters"
	application := module + "/internal/application"
	var violations []string
	add := func(pkg, imp, rule string) {
		violations = append(violations, strings.TrimPrefix(pkg, module+"/")+" imports "+strings.TrimPrefix(imp, module+"/")+": "+rule)
	}
	frameworks := regexp.MustCompile(`^(github\.com/gofiber/fiber|gorm\.io/|database/sql$)`)

	for _, p := range pkgs {
		mod, rest, inModule := moduleOf(module, p.ImportPath)
		for _, imp := range p.Imports {
			if databaseBoundaryViolation(module, p.ImportPath, imp) {
				add(p.ImportPath, imp, "database infrastructure dependency violates layer boundaries")
			}
			// Rule 1: module domain, port and application stay free of frameworks, adapters and other modules.
			if inModule && (within(rest, "domain") || within(rest, "port") || within(rest, "application")) {
				if frameworks.MatchString(imp) {
					add(p.ImportPath, imp, "domain/port/application must not import frameworks or database packages")
				}
				if strings.HasPrefix(imp, adapters+"/") {
					add(p.ImportPath, imp, "domain/port/application must not import internal/adapters")
				}
			}
			// Rule 2: modules reach each other only through <group>/<name>/api.
			if inModule {
				if other, otherRest, ok := moduleOf(module, imp); ok && other != mod && !within(otherRest, "api") {
					add(p.ImportPath, imp, "modules may import another module only through its api package")
				}
			}
			// Rule 3: the shared kernel depends on neither modules nor adapters.
			if strings.HasPrefix(p.ImportPath, application+"/") {
				if strings.HasPrefix(imp, module+"/internal/modules/") || strings.HasPrefix(imp, adapters+"/") {
					add(p.ImportPath, imp, "internal/application must not import modules or adapters")
				}
			}
			// Rule 4: the shared GraphQL transport never imports module code; clients/ bridges to module api packages.
			if p.ImportPath == adapters+"/graphql" && strings.HasPrefix(imp, module+"/internal/modules/") {
				add(p.ImportPath, imp, "internal/adapters/graphql must use its own ports; bridge through graphql/clients")
			}
			// Rule 6: the shared REST routing tree stays free of module code; route is a leaf contract.
			httpTree := adapters + "/http/"
			if p.ImportPath == httpTree+"route" && strings.HasPrefix(imp, module+"/") {
				add(p.ImportPath, imp, "internal/adapters/http/route must not import repository packages")
			}
			if (p.ImportPath == httpTree+"route" || p.ImportPath == httpTree+"handlers" || p.ImportPath == httpTree+"routers") &&
				strings.HasPrefix(imp, module+"/internal/modules/") {
				add(p.ImportPath, imp, "shared REST route/handlers/routers must not import modules")
			}
			// Rule 5: persistence models are private to their module.
			if other, otherRest, ok := moduleOf(module, imp); ok && within(otherRest, "adapter/repository/models") && (!inModule || other != mod) {
				add(p.ImportPath, imp, "persistence models must not be imported outside their module")
			}
		}
	}
	sort.Strings(violations)
	if len(violations) > 0 {
		t.Fatalf("%d dependency rule violation(s):\n  %s", len(violations), strings.Join(violations, "\n  "))
	}
}
