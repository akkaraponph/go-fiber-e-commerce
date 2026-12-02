package http_test

import (
	"context"
	"fmt"
	"io"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/refactorroom/go-fiber-e-commerce/internal/adapters/http/route"
	httpadapter "github.com/refactorroom/go-fiber-e-commerce/internal/modules/storefront/catalog/adapter/http"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/storefront/catalog/domain"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/storefront/catalog/port"
)

type stub struct {
	port.Catalog
	limit, offset int
}

func (s *stub) Categories(_ context.Context, limit, offset int) ([]domain.Category, error) {
	s.limit, s.offset = limit, offset
	return []domain.Category{{Name: "bags"}}, nil
}

func entries(groups []route.Group) []string {
	var out []string
	for _, g := range groups {
		for _, r := range g.Routes {
			out = append(out, fmt.Sprintf("%s %s%s mw=%d gmw=%d", r.Method, g.Prefix, r.Path, len(r.Middleware), len(g.Middleware)))
		}
	}
	return out
}

func TestRoutesTable(t *testing.T) {
	want := []string{
		"GET /categories mw=0 gmw=0", "POST /categories mw=1 gmw=0", "GET /products mw=0 gmw=0",
		"GET /products/:id mw=0 gmw=0", "POST /products mw=1 gmw=0", "PUT /products/:id mw=1 gmw=0",
		"DELETE /products/:id mw=1 gmw=0", "POST /products/:id/images mw=1 gmw=0",
		"POST /products/:id/variants mw=1 gmw=0", "POST /products/:id/inventory/adjustments mw=1 gmw=0",
	}
	got := entries(httpadapter.New(&stub{}).Routes())
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Fatalf("routes\n got %v\nwant %v", got, want)
	}
}

// A handler works without the route table: it is mounted here by hand.
func TestHandlerWithoutRouter(t *testing.T) {
	s := &stub{}
	app := fiber.New()
	app.Get("/x", httpadapter.New(s).Categories)
	res, err := app.Test(httptest.NewRequest("GET", "/x?limit=5&offset=2", nil))
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(res.Body)
	if res.StatusCode != 200 || s.limit != 5 || s.offset != 2 {
		t.Fatalf("status %d limit %d offset %d body %s", res.StatusCode, s.limit, s.offset, body)
	}
}
