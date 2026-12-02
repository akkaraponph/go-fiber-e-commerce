package http_test

import (
	"context"
	"io"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/refactorroom/go-fiber-e-commerce/internal/adapters/http/middleware"
	"github.com/refactorroom/go-fiber-e-commerce/internal/adapters/http/route"
	"github.com/refactorroom/go-fiber-e-commerce/internal/adapters/http/server"
	httpadapter "github.com/refactorroom/go-fiber-e-commerce/internal/modules/storefront/shopping_cart/adapter/http"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/storefront/shopping_cart/api"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/storefront/shopping_cart/application"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/storefront/shopping_cart/domain"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/storefront/shopping_cart/port"
)

type stubSvc struct {
	known    uuid.UUID
	gotActor uuid.UUID
	addErr   error
}

func (s *stubSvc) Create(_ context.Context, a uuid.UUID) (*domain.Cart, error) {
	s.gotActor = a
	return &domain.Cart{ID: s.known, UserID: a}, nil
}
func (s *stubSvc) GetByID(_ context.Context, a, id uuid.UUID) (*domain.Cart, error) {
	s.gotActor = a
	if id != s.known {
		return nil, port.ErrNotFound
	}
	return &domain.Cart{ID: id, Items: []domain.CartItem{}}, nil
}
func (s *stubSvc) AddItem(_ context.Context, a, id uuid.UUID, in port.AddItemInput) (*domain.CartItem, error) {
	s.gotActor = a
	if id != s.known {
		return nil, port.ErrNotFound
	}
	if s.addErr != nil {
		return nil, s.addErr
	}
	if in.Quantity <= 0 {
		return nil, application.ErrInvalidInput
	}
	return &domain.CartItem{ID: uuid.New(), CartID: id, Quantity: in.Quantity}, nil
}
func (s *stubSvc) CheckoutActive(context.Context, uuid.UUID) (api.Snapshot, error) {
	return api.Snapshot{}, nil
}

func TestCartHandler(t *testing.T) {
	known, user := uuid.New(), uuid.NewString()
	pid := uuid.NewString()
	tests := []struct {
		name, method, path, body, user string
		addErr                         error
		want                           int
	}{
		{"create ok", "POST", "/v1/carts/", "", user, nil, 201},
		{"get ok", "GET", "/v1/carts/" + known.String(), "", user, nil, 200},
		{"get missing", "GET", "/v1/carts/" + uuid.NewString(), "", user, nil, 404},
		{"get bad id", "GET", "/v1/carts/x", "", user, nil, 400},
		{"add item ok", "POST", "/v1/carts/" + known.String() + "/items", `{"product_id":"` + pid + `","quantity":1,"unit_price_minor":200}`, user, nil, 201},
		{"add item zero qty", "POST", "/v1/carts/" + known.String() + "/items", `{"product_id":"` + pid + `","quantity":0}`, user, nil, 400},
		{"add item missing cart", "POST", "/v1/carts/" + uuid.NewString() + "/items", `{"product_id":"` + pid + `","quantity":1}`, user, nil, 404},
		{"add item completed cart", "POST", "/v1/carts/" + known.String() + "/items", `{"product_id":"` + pid + `","quantity":1}`, user, port.ErrNotActive, 409},
		{"add item bad json", "POST", "/v1/carts/" + known.String() + "/items", `{`, user, nil, 400},
		{"no identity", "POST", "/v1/carts/", "", "", nil, 401},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := &stubSvc{known: known, addErr: tt.addErr}
			app := fiber.New(fiber.Config{ErrorHandler: server.ErrorHandler})
			v1 := app.Group("/v1")
			v1.Use(middleware.DevAuth())
			route.Mount(v1, httpadapter.New(svc).Routes()...)
			req := httptest.NewRequest(tt.method, tt.path, strings.NewReader(tt.body))
			req.Header.Set("Content-Type", "application/json")
			if tt.user != "" {
				req.Header.Set("X-User-ID", tt.user)
			}
			resp, err := app.Test(req)
			if err != nil {
				t.Fatal(err)
			}
			b, _ := io.ReadAll(resp.Body)
			if resp.StatusCode != tt.want {
				t.Fatalf("status %d want %d: %s", resp.StatusCode, tt.want, b)
			}
			if tt.user != "" && tt.want < 400 && svc.gotActor.String() != tt.user {
				t.Fatalf("service saw actor %v, want %s", svc.gotActor, tt.user)
			}
		})
	}
}
