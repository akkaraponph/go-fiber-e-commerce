package http_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	httpadapter "github.com/billowdev/go-fiber-e-commerce/internal/modules/order/adapters/http"
	"github.com/billowdev/go-fiber-e-commerce/internal/modules/order/application/ports"
	"github.com/billowdev/go-fiber-e-commerce/internal/modules/order/application/service"
	"github.com/billowdev/go-fiber-e-commerce/internal/modules/order/domain"
	"github.com/billowdev/go-fiber-e-commerce/pkg/configs"
	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
)

type stubSvc struct {
	get func(uuid.UUID) (*domain.Order, error)
}

func (s stubSvc) Create(_ context.Context, in ports.CreateOrderInput) (*domain.Order, error) {
	if in.TotalPrice < 0 {
		return nil, service.ErrInvalidInput
	}
	return &domain.Order{ID: uuid.New(), TotalPrice: in.TotalPrice, CreatedBy: in.CreatedBy}, nil
}
func (s stubSvc) GetByID(_ context.Context, id uuid.UUID) (*domain.Order, error) { return s.get(id) }
func (s stubSvc) List(_ context.Context, l, o int) (ports.Page[domain.Order], error) {
	return ports.Page[domain.Order]{Items: []domain.Order{}, Total: 0, Limit: l, Offset: o}, nil
}

func newApp(svc ports.OrderService) *fiber.App {
	app := fiber.New(fiber.Config{ErrorHandler: configs.ErrorHandler})
	httpadapter.NewOrderHandler(svc).Register(app.Group("/v1"))
	return app
}

func do(t *testing.T, app *fiber.App, method, path, body string) (int, string) {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, string(b)
}

func TestOrderHandler(t *testing.T) {
	id := uuid.New()
	app := newApp(stubSvc{get: func(g uuid.UUID) (*domain.Order, error) {
		if g == id {
			return &domain.Order{ID: id}, nil
		}
		return nil, ports.ErrNotFound
	}})
	tests := []struct {
		name, method, path, body string
		want                     int
	}{
		{"create ok", "POST", "/v1/orders/", `{"total_price":5,"created_by":"` + uuid.NewString() + `"}`, http.StatusCreated},
		{"create bad json", "POST", "/v1/orders/", `{`, http.StatusBadRequest},
		{"create invalid input", "POST", "/v1/orders/", `{"total_price":-1}`, http.StatusBadRequest},
		{"get ok", "GET", "/v1/orders/" + id.String(), "", http.StatusOK},
		{"get not found", "GET", "/v1/orders/" + uuid.NewString(), "", http.StatusNotFound},
		{"get bad uuid", "GET", "/v1/orders/nope", "", http.StatusBadRequest},
		{"list", "GET", "/v1/orders/?limit=5&offset=2", "", http.StatusOK},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			code, body := do(t, app, tt.method, tt.path, tt.body)
			if code != tt.want {
				t.Fatalf("status = %d, want %d (body %s)", code, tt.want, body)
			}
			if code >= 400 {
				var e struct {
					Error struct {
						Code    int
						Message string
					}
				}
				if err := json.Unmarshal([]byte(body), &e); err != nil || e.Error.Code != code || e.Error.Message == "" {
					t.Fatalf("error body not in standard shape: %s", body)
				}
			}
		})
	}
}

func TestListEchoesPaging(t *testing.T) {
	app := newApp(stubSvc{})
	_, body := do(t, app, "GET", "/v1/orders/?limit=5&offset=2", "")
	var p struct{ Limit, Offset int }
	if err := json.Unmarshal([]byte(body), &p); err != nil || p.Limit != 5 || p.Offset != 2 {
		t.Fatalf("body = %s", body)
	}
}
