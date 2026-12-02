package app_test

import (
	"fmt"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/refactorroom/go-fiber-e-commerce/internal/adapters/app"
	"github.com/refactorroom/go-fiber-e-commerce/internal/adapters/http/server"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/identity/accounts"
	pgdriver "gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// baselineRoutes is the REST surface captured from the assembled app on 2026-12-02, in per-method
// registration order. "h" is the Fiber handler count: 2 means one per-route middleware plus the handler.
const baselineRoutes = `
GET /health h=1
GET /v1/me/ h=1
GET /v1/me/profile h=1
GET /v1/admin/roles h=1
GET /v1/admin/emails h=1
GET /v1/categories h=1
GET /v1/products h=1
GET /v1/products/:id h=1
GET /v1/admin/coupons/ h=1
GET /v1/carts/active h=1
GET /v1/carts/:id h=1
GET /v1/orders/ h=1
GET /v1/orders/:id h=1
GET /v1/orders/:id/details h=1
GET /v1/admin/orders h=2
GET /v1/products/:id/reviews h=1
GET /v1/orders/:id/shipping-review h=2
GET /v1/admin/reviews/:kind h=1
GET /v1/admin/audit h=2
POST /v1/auth/register h=1
POST /v1/auth/login h=1
POST /v1/auth/refresh h=1
POST /v1/auth/logout h=2
POST /v1/auth/login/verify h=1
POST /v1/auth/oauth/google/start h=1
POST /v1/auth/oauth/google/exchange h=1
POST /v1/auth/oauth/google/link/start h=2
POST /v1/auth/oauth/google/link/exchange h=2
POST /v1/me/email/verification h=1
POST /v1/me/email/verify h=1
POST /v1/categories h=2
POST /v1/products h=2
POST /v1/products/:id/images h=2
POST /v1/products/:id/variants h=2
POST /v1/products/:id/inventory/adjustments h=2
POST /v1/admin/coupons/ h=1
POST /v1/carts/ h=1
POST /v1/carts/:id/items h=1
POST /v1/orders/ h=1
POST /v1/orders/checkout h=1
POST /v1/orders/:id/cancel h=1
POST /v1/orders/:id/payments h=1
POST /v1/orders/:id/ship h=1
POST /v1/orders/:id/deliver h=1
POST /v1/graphql h=1
POST /v1/products/:id/reviews h=2
POST /v1/orders/:id/shipping-review h=2
PUT /v1/me/profile h=1
PUT /v1/me/two-factor h=1
PUT /v1/admin/users/:id/role h=1
PUT /v1/products/:id h=2
PUT /v1/carts/:id/items/:item h=1
PUT /v1/admin/reviews/:kind/:id/status h=1
DELETE /v1/auth/oauth/google/link h=2
DELETE /v1/products/:id h=2
DELETE /v1/admin/coupons/:id h=1
DELETE /v1/carts/:id/items/:item h=1
`

func newRouteApp(t *testing.T) *fiber.App {
	t.Helper()
	db, err := gorm.Open(pgdriver.Open("postgres://nobody@127.0.0.1:1/none?sslmode=disable&connect_timeout=1"),
		&gorm.Config{DisableAutomaticPing: true})
	if err != nil {
		t.Fatal(err)
	}
	infra := app.NewInfra(db)
	identity, err := accounts.New(infra.Store, infra.Transactor, infra.Audit, accounts.Options{})
	if err != nil {
		t.Fatal(err)
	}
	s := server.New(&server.Params{Port: "0"})
	app.Register(s, infra, identity)
	return s
}

func TestRouteManifest(t *testing.T) {
	var got []string
	for _, r := range newRouteApp(t).GetRoutes(true) {
		switch r.Method {
		case "GET", "POST", "PUT", "DELETE":
			got = append(got, fmt.Sprintf("%s %s h=%d", r.Method, r.Path, len(r.Handlers)))
		}
	}
	want := strings.Fields(strings.ReplaceAll(strings.TrimSpace(baselineRoutes), "\n", " "))
	var wantLines []string
	for i := 0; i+2 < len(want)+0 && i < len(want); i += 3 {
		wantLines = append(wantLines, want[i]+" "+want[i+1]+" "+want[i+2])
	}
	if len(got) != len(wantLines) {
		t.Fatalf("route count = %d, want %d\ngot:\n%s", len(got), len(wantLines), strings.Join(got, "\n"))
	}
	for i := range wantLines {
		if got[i] != wantLines[i] {
			t.Fatalf("route %d = %q, want %q", i, got[i], wantLines[i])
		}
	}
}

func TestPrefixMiddlewareAndTrailingSlash(t *testing.T) {
	s := newRouteApp(t)
	for _, tc := range []struct {
		method, path string
		status       int
	}{
		{"GET", "/v1/admin/nope", 401}, {"GET", "/v1/me/nope", 401}, {"GET", "/v1/nope", 404},
		{"GET", "/v1/orders", 401}, {"GET", "/v1/orders/", 401}, {"GET", "/v1/carts/active", 401},
		{"GET", "/v1/products/x/reviews", 400},
	} {
		res, err := s.Test(httptest.NewRequest(tc.method, tc.path, nil))
		if err != nil {
			t.Fatal(err)
		}
		if res.StatusCode != tc.status {
			t.Errorf("%s %s = %d, want %d", tc.method, tc.path, res.StatusCode, tc.status)
		}
	}
}
