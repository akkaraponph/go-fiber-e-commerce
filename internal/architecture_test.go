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

// accountsBoundaryViolation keeps the relocated accounts packages behind the
// same boundaries they had while accounts was a module.
func accountsBoundaryViolation(module, pkg, imp string) bool {
	adapters := module + "/internal/adapters"
	application := module + "/internal/application"
	_, _, inModule := moduleOf(module, pkg)
	accountsCore := within(imp, application+"/domain/accounts") ||
		within(imp, application+"/ports/accounts") || within(imp, application+"/services/accounts")
	accountsAdapters := within(imp, adapters+"/accounts")
	if inModule && (accountsCore || accountsAdapters) {
		return true
	}
	if pkg == adapters+"/graphql" && accountsAdapters {
		return true
	}
	httpTree := adapters + "/http/"
	return (pkg == httpTree+"route" || pkg == httpTree+"handlers" || pkg == httpTree+"routers") && accountsAdapters
}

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

func TestAccountsBoundaryViolation(t *testing.T) {
	const module = "example.com/project"
	for _, tc := range []struct {
		name, pkg, imp string
		want           bool
	}{
		{"storefront cannot import accounts service", "/internal/modules/storefront/order/application", "/internal/application/services/accounts", true},
		{"storefront cannot import accounts adapter", "/internal/modules/storefront/order/adapter/repository", "/internal/adapters/accounts/repository", true},
		{"graphql cannot import accounts repository", "/internal/adapters/graphql", "/internal/adapters/accounts/repository", true},
		{"shared handler cannot import accounts composition root", "/internal/adapters/http/handlers", "/internal/adapters/accounts", true},
		{"shared router cannot import accounts HTTP adapter", "/internal/adapters/http/routers", "/internal/adapters/accounts/http", true},
		{"app composition may import accounts composition root", "/internal/adapters/app", "/internal/adapters/accounts", false},
		{"accounts composition may import its adapter", "/internal/adapters/accounts", "/internal/adapters/accounts/repository", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := accountsBoundaryViolation(module, module+tc.pkg, module+tc.imp); got != tc.want {
				t.Fatalf("got %v, want %v", got, tc.want)
			}
		})
	}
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
		{"accounts domain cannot import database", "/internal/application/domain/accounts", "/internal/platform/database/postgres", true},
		{"accounts service cannot import shared models", "/internal/application/services/accounts", "/internal/platform/database/models", true},
		{"accounts adapter may import shared models", "/internal/adapters/accounts/repository", "/internal/platform/database/models", false},
		{"domain cannot import database models", "/internal/modules/store/catalog/domain", "/internal/platform/database/models", true},
		{"accounts service cannot import database models", "/internal/application/services/accounts", "/internal/platform/database/models", true},
		{"accounts repository may import platform", "/internal/adapters/accounts/repository", "/internal/platform/database/postgres", false},
		{"order repository may import database models", "/internal/modules/storefront/order/adapter/repository", "/internal/platform/database/models", false},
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
	for _, pkg := range []string{"/internal/application/domain/accounts", "/internal/application/ports/accounts", "/internal/application/services/accounts"} {
		for _, imp := range []string{"database/sql", "gorm.io/gorm", "github.com/jackc/pgx/v5/pgconn"} {
			if !databaseBoundaryViolation(module, module+pkg, imp) {
				t.Errorf("%s must not import %s", pkg, imp)
			}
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
			if accountsBoundaryViolation(module, p.ImportPath, imp) {
				add(p.ImportPath, imp, "accounts packages must remain behind module, GraphQL, and shared REST boundaries")
			}
			if databaseBoundaryViolation(module, p.ImportPath, imp) {
				add(p.ImportPath, imp, "database infrastructure dependency violates layer boundaries")
			}
			// Rule 1: module domain, port and application stay free of frameworks, adapters and other modules.
			if (inModule && (within(rest, "domain") || within(rest, "port") || within(rest, "application"))) || strings.HasPrefix(p.ImportPath, application+"/") {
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
			if p.ImportPath == httpTree+"route" || p.ImportPath == httpTree+"handlers" || p.ImportPath == httpTree+"routers" {
				if strings.HasPrefix(imp, module+"/internal/modules/") {
					add(p.ImportPath, imp, "shared REST route/handlers/routers must not import modules")
				}
			}
			// Rule 5: any module-local persistence models stay private to their module; shared GORM models live in internal/platform/database/models (blocked from core by databaseBoundaryViolation).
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
