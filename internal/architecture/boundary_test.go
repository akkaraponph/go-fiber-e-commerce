package architecture

import (
	"encoding/json"
	"fmt"
	"go/parser"
	"go/token"
	"io"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

const module = "github.com/refactorroom/go-fiber-e-commerce"

type goPackage struct {
	ImportPath string
	Dir        string
	GoFiles    []string
	CgoFiles   []string
}

// coreContexts are bounded contexts hosted under internal/core that follow the
// module layout (domain, application, adapters, module.go).
var coreContexts = map[string]bool{"accounts": true}

func protected(path string) bool {
	if path == module+"/internal/core" {
		return true
	}
	if rest, ok := strings.CutPrefix(path, module+"/internal/core/"); ok {
		parts := strings.Split(rest, "/")
		if !coreContexts[parts[0]] {
			return true
		}
		// A bounded context hosted under core keeps its domain and application
		// layers protected; its adapters and composition root may use infrastructure.
		return len(parts) >= 2 && (parts[1] == "domain" || parts[1] == "application")
	}
	parts := strings.Split(strings.TrimPrefix(path, module+"/internal/modules/"), "/")
	return strings.HasPrefix(path, module+"/internal/modules/") && len(parts) >= 2 && (parts[1] == "domain" || parts[1] == "application")
}

func forbidden(owner, imported string) bool {
	for _, prefix := range []string{"github.com/gofiber/fiber", "gorm.io/", "github.com/jackc/pgx", "github.com/lib/pq", "database/sql", module + "/internal/adapters/"} {
		if strings.HasPrefix(imported, prefix) {
			return true
		}
	}
	if strings.Contains(strings.Split(imported, "/")[0], ".") && !strings.HasPrefix(imported, module+"/") && imported != "github.com/google/uuid" {
		return true
	}
	prefix := module + "/internal/modules/"
	if !strings.HasPrefix(imported, prefix) {
		return false
	}
	if owner == module+"/internal/core" || strings.HasPrefix(owner, module+"/internal/core/") {
		return true
	}
	parts := strings.Split(strings.TrimPrefix(imported, prefix), "/")
	if len(parts) == 1 || (len(parts) > 1 && parts[1] == "adapters") {
		return true
	}
	ownerParts := strings.Split(strings.TrimPrefix(owner, prefix), "/")
	return strings.HasPrefix(owner, prefix) && len(parts) > 1 && ownerParts[0] != parts[0] && parts[1] != "api"
}

func importsFromFile(path string) ([]string, error) {
	file, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.ImportsOnly)
	if err != nil {
		return nil, err
	}
	var result []string
	for _, spec := range file.Imports {
		p, err := strconv.Unquote(spec.Path.Value)
		if err != nil {
			return nil, err
		}
		result = append(result, p)
	}
	return result, nil
}

func TestDependencyBoundaries(t *testing.T) {
	cmd := exec.Command("go", "list", "-json", "./...")
	cmd.Dir = "../.."
	output, err := cmd.Output()
	if err != nil {
		t.Fatalf("go list: %v", err)
	}
	dec := json.NewDecoder(strings.NewReader(string(output)))
	for {
		var p goPackage
		if err := dec.Decode(&p); err == io.EOF {
			break
		} else if err != nil {
			t.Fatal(err)
		}
		if !protected(p.ImportPath) {
			continue
		}
		for _, file := range append(p.GoFiles, p.CgoFiles...) {
			imports, err := importsFromFile(filepath.Join(p.Dir, file))
			if err != nil {
				t.Fatal(err)
			}
			for _, imp := range imports {
				if forbidden(p.ImportPath, imp) {
					t.Error(fmt.Sprintf("%s imports prohibited %s", p.ImportPath, imp))
				}
			}
		}
	}
}

func TestBoundaryFixtures(t *testing.T) {
	owner := module + "/internal/modules/order/application/service"
	for _, tc := range []struct {
		file string
		want bool
	}{
		{"testdata/allowed.go", false}, {"testdata/forbidden.go", true},
	} {
		t.Run(tc.file, func(t *testing.T) {
			imports, err := importsFromFile(tc.file)
			if err != nil {
				t.Fatal(err)
			}
			if len(imports) != 1 {
				t.Fatalf("expected one import, got %d", len(imports))
			}
			if got := forbidden(owner, imports[0]); got != tc.want {
				t.Fatalf("forbidden(%q) = %v, want %v", imports[0], got, tc.want)
			}
		})
	}
}

func TestProtectedCoreAndThirdPartyImports(t *testing.T) {
	root := module + "/internal/core"
	if !protected(root) {
		t.Fatal("core root must be protected")
	}
	for _, path := range []string{"github.com/go-sql-driver/mysql", "modernc.org/sqlite", "github.com/99designs/gqlgen/graphql", module + "/internal/modules/order/api"} {
		if !forbidden(root, path) {
			t.Errorf("core must not import %s", path)
		}
	}
	if forbidden(root, "github.com/google/uuid") {
		t.Fatal("UUID should be allowed")
	}
}
