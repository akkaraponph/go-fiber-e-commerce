package http_test

import (
	"context"
	"io"
	"net/http/httptest"
	"strings"
	"testing"

	httpadapter "github.com/billowdev/go-fiber-e-commerce/internal/modules/shopping_cart/adapters/http"
	"github.com/billowdev/go-fiber-e-commerce/internal/modules/shopping_cart/application/ports"
	"github.com/billowdev/go-fiber-e-commerce/internal/modules/shopping_cart/application/service"
	"github.com/billowdev/go-fiber-e-commerce/internal/modules/shopping_cart/domain"
	"github.com/billowdev/go-fiber-e-commerce/pkg/configs"
	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
)

type stubSvc struct{ known uuid.UUID }

func (s stubSvc) Create(_ context.Context, u uuid.UUID) (*domain.Cart, error) {
	if u == uuid.Nil {
		return nil, service.ErrInvalidInput
	}
	return &domain.Cart{ID: s.known, UserID: u}, nil
}
func (s stubSvc) GetByID(_ context.Context, id uuid.UUID) (*domain.Cart, error) {
	if id != s.known {
		return nil, ports.ErrNotFound
	}
	return &domain.Cart{ID: id, Items: []domain.CartItem{}}, nil
}
func (s stubSvc) AddItem(ctx context.Context, id uuid.UUID, in ports.AddItemInput) (*domain.CartItem, error) {
	if id != s.known {
		return nil, ports.ErrNotFound
	}
	if in.Quantity <= 0 {
		return nil, service.ErrInvalidInput
	}
	return &domain.CartItem{ID: uuid.New(), CartID: id, Quantity: in.Quantity}, nil
}

func TestCartHandler(t *testing.T) {
	known := uuid.New()
	app := fiber.New(fiber.Config{ErrorHandler: configs.ErrorHandler})
	httpadapter.NewCartHandler(stubSvc{known: known}).Register(app.Group("/v1"))
	pid := uuid.NewString()
	tests := []struct {
		name, method, path, body string
		want                     int
	}{
		{"create ok", "POST", "/v1/carts/", `{"user_id":"` + uuid.NewString() + `"}`, 201},
		{"create missing user", "POST", "/v1/carts/", `{}`, 400},
		{"get ok", "GET", "/v1/carts/" + known.String(), "", 200},
		{"get missing", "GET", "/v1/carts/" + uuid.NewString(), "", 404},
		{"get bad id", "GET", "/v1/carts/x", "", 400},
		{"add item ok", "POST", "/v1/carts/" + known.String() + "/items", `{"product_id":"` + pid + `","quantity":1,"unit_price":2}`, 201},
		{"add item zero qty", "POST", "/v1/carts/" + known.String() + "/items", `{"product_id":"` + pid + `","quantity":0}`, 400},
		{"add item missing cart", "POST", "/v1/carts/" + uuid.NewString() + "/items", `{"product_id":"` + pid + `","quantity":1}`, 404},
		{"add item bad json", "POST", "/v1/carts/" + known.String() + "/items", `{`, 400},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(tt.method, tt.path, strings.NewReader(tt.body))
			req.Header.Set("Content-Type", "application/json")
			resp, err := app.Test(req)
			if err != nil {
				t.Fatal(err)
			}
			b, _ := io.ReadAll(resp.Body)
			if resp.StatusCode != tt.want {
				t.Fatalf("status %d want %d: %s", resp.StatusCode, tt.want, b)
			}
		})
	}
}
