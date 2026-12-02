package http_test

import (
	"context"
	"fmt"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/refactorroom/go-fiber-e-commerce/internal/adapters/http/middleware"
	"github.com/refactorroom/go-fiber-e-commerce/internal/adapters/http/route"
	httpadapter "github.com/refactorroom/go-fiber-e-commerce/internal/modules/storefront/order/adapter/http"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/storefront/order/domain"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/storefront/order/port"
)

// basicStub is an OrderService only; it is not a Storefront.
type basicStub struct {
	port.OrderService
	checkout int
}

func (s *basicStub) Checkout(context.Context, uuid.UUID) (*domain.Order, error) {
	s.checkout++
	return &domain.Order{}, nil
}

type storefrontStub struct {
	port.Storefront
	checkout, withDetails int
}

func (s *storefrontStub) Checkout(context.Context, uuid.UUID) (*domain.Order, error) {
	s.checkout++
	return &domain.Order{}, nil
}

func (s *storefrontStub) CheckoutWithDetails(context.Context, uuid.UUID, port.CheckoutOptions) (*domain.Order, error) {
	s.withDetails++
	return &domain.Order{}, nil
}

func listing(groups []route.Group) []string {
	var out []string
	for _, g := range groups {
		for _, r := range g.Routes {
			out = append(out, fmt.Sprintf("%s %s%s", r.Method, g.Prefix, r.Path))
		}
	}
	return out
}

func TestRouteSetsPerConstructor(t *testing.T) {
	basic := []string{"POST /orders/", "GET /orders/", "POST /orders/checkout", "GET /orders/:id", "POST /orders/:id/cancel"}
	full := append(append([]string{}, basic...), "GET /orders/:id/details", "POST /orders/:id/payments",
		"POST /orders/:id/ship", "POST /orders/:id/deliver", "GET /admin/orders")
	if got := listing(httpadapter.New(&basicStub{}).Routes()); fmt.Sprint(got) != fmt.Sprint(basic) {
		t.Fatalf("basic routes %v", got)
	}
	groups := httpadapter.NewStorefront(&storefrontStub{}).Routes()
	if got := listing(groups); fmt.Sprint(got) != fmt.Sprint(full) {
		t.Fatalf("storefront routes %v", got)
	}
	if len(groups[0].Middleware) != 1 || len(groups[1].Middleware) != 0 || len(groups[1].Routes[0].Middleware) != 1 {
		t.Fatal("/orders needs group auth; /admin/orders needs per-route auth")
	}
}

func post(t *testing.T, h *httpadapter.Handler, body string) int {
	t.Helper()
	app := fiber.New()
	app.Use(middleware.DevAuth())
	route.Mount(app, h.Routes()...)
	req := httptest.NewRequest("POST", "/orders/checkout", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-User-ID", uuid.NewString())
	res, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	return res.StatusCode
}

func TestCheckoutBodyHandling(t *testing.T) {
	sf := &storefrontStub{}
	if post(t, httpadapter.NewStorefront(sf), "") != 201 || sf.checkout != 1 || sf.withDetails != 0 {
		t.Fatalf("empty body: checkout=%d withDetails=%d", sf.checkout, sf.withDetails)
	}
	if post(t, httpadapter.NewStorefront(sf), `{"coupon_code":"X"}`) != 201 || sf.withDetails != 1 {
		t.Fatalf("json body must use CheckoutWithDetails: %d", sf.withDetails)
	}
	basic := &basicStub{}
	if post(t, httpadapter.New(basic), `{"coupon_code":"X"}`) != 201 || basic.checkout != 1 {
		t.Fatalf("basic handler must always use Checkout: %d", basic.checkout)
	}
}
