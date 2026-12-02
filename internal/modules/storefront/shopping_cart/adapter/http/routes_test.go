package http_test

import (
	"context"
	"fmt"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/refactorroom/go-fiber-e-commerce/internal/adapters/http/middleware"
	"github.com/refactorroom/go-fiber-e-commerce/internal/adapters/http/route"
	httpadapter "github.com/refactorroom/go-fiber-e-commerce/internal/modules/storefront/shopping_cart/adapter/http"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/storefront/shopping_cart/domain"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/storefront/shopping_cart/port"
)

type editableStub struct {
	port.EditableCartService
	active int
}

func (s *editableStub) Active(context.Context, uuid.UUID) (*domain.Cart, error) {
	s.active++
	return &domain.Cart{}, nil
}

func paths(h *httpadapter.Handler) []string {
	var out []string
	for _, g := range h.Routes() {
		for _, r := range g.Routes {
			out = append(out, r.Method+" "+g.Prefix+r.Path)
		}
	}
	return out
}

func TestRouteSetsPerConstructor(t *testing.T) {
	basic := []string{"POST /carts/", "GET /carts/:id", "POST /carts/:id/items"}
	editable := []string{"POST /carts/", "GET /carts/active", "PUT /carts/:id/items/:item",
		"DELETE /carts/:id/items/:item", "GET /carts/:id", "POST /carts/:id/items"}
	if got := paths(httpadapter.New(&stubSvc{})); fmt.Sprint(got) != fmt.Sprint(basic) {
		t.Fatalf("basic %v", got)
	}
	if got := paths(httpadapter.NewEditable(&editableStub{})); fmt.Sprint(got) != fmt.Sprint(editable) {
		t.Fatalf("editable %v", got)
	}
}

func TestActiveRouteBeatsIDRoute(t *testing.T) {
	user := uuid.NewString()
	get := func(h *httpadapter.Handler) int {
		app := fiber.New()
		app.Use(middleware.DevAuth())
		route.Mount(app, h.Routes()...)
		req := httptest.NewRequest("GET", "/carts/active", nil)
		req.Header.Set("X-User-ID", user)
		res, err := app.Test(req)
		if err != nil {
			t.Fatal(err)
		}
		return res.StatusCode
	}
	s := &editableStub{}
	if get(httpadapter.NewEditable(s)) != 200 || s.active != 1 {
		t.Fatalf("GET /carts/active must reach the editor handler (calls=%d)", s.active)
	}
	if got := get(httpadapter.New(&stubSvc{})); got != 400 {
		t.Fatalf("basic handler treats active as an id: status %d, want 400", got)
	}
}
