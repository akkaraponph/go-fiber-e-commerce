package http_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/refactorroom/go-fiber-e-commerce/internal/adapters/http/middleware"
	"github.com/refactorroom/go-fiber-e-commerce/internal/adapters/http/route"
	"github.com/refactorroom/go-fiber-e-commerce/internal/adapters/http/server"
	httpadapter "github.com/refactorroom/go-fiber-e-commerce/internal/modules/storefront/order/adapter/http"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/storefront/order/application"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/storefront/order/domain"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/storefront/order/port"
)

// stubSvc records the actor each call received and returns canned errors.
type stubSvc struct {
	known     uuid.UUID
	err       error
	gotActor  uuid.UUID
	gotLimit  int
	gotOffset int
}

func (s *stubSvc) Create(_ context.Context, a uuid.UUID, in port.CreateOrderInput) (*domain.Order, error) {
	s.gotActor = a
	if in.TotalAmount < 0 {
		return nil, application.ErrInvalidInput
	}
	return &domain.Order{ID: uuid.New(), TotalAmount: in.TotalAmount, CreatedBy: a}, nil
}
func (s *stubSvc) GetByID(_ context.Context, a, id uuid.UUID) (*domain.Order, error) {
	s.gotActor = a
	if id != s.known {
		return nil, port.ErrNotFound
	}
	return &domain.Order{ID: id}, nil
}
func (s *stubSvc) List(_ context.Context, a uuid.UUID, l, o int) (port.Page[domain.Order], error) {
	s.gotActor, s.gotLimit, s.gotOffset = a, l, o
	return port.Page[domain.Order]{Items: []domain.Order{}, Limit: l, Offset: o}, nil
}
func (s *stubSvc) Cancel(_ context.Context, a, id uuid.UUID) (*domain.Order, error) {
	s.gotActor = a
	return &domain.Order{ID: id, Status: domain.StatusCancelled}, s.err
}
func (s *stubSvc) Checkout(_ context.Context, a uuid.UUID) (*domain.Order, error) {
	s.gotActor = a
	if s.err != nil {
		return nil, s.err
	}
	return &domain.Order{ID: uuid.New(), CreatedBy: a}, nil
}

func newApp(svc port.OrderService) *fiber.App {
	app := fiber.New(fiber.Config{ErrorHandler: server.ErrorHandler})
	v1 := app.Group("/v1")
	v1.Use(middleware.DevAuth())
	route.Mount(v1, httpadapter.New(svc).Routes()...)
	return app
}

func do(t *testing.T, app *fiber.App, method, path, body, user string) (int, string) {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	if user != "" {
		req.Header.Set("X-User-ID", user)
	}
	resp, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, string(b)
}

func TestOrderHandler(t *testing.T) {
	id, user := uuid.New(), uuid.NewString()
	tests := []struct {
		name, method, path, body, user string
		err                            error
		want                           int
	}{
		{"create ok", "POST", "/v1/orders/", `{"total_amount":500}`, user, nil, 201},
		{"create bad json", "POST", "/v1/orders/", `{`, user, nil, 400},
		{"create invalid", "POST", "/v1/orders/", `{"total_amount":-1}`, user, nil, 400},
		{"get ok", "GET", "/v1/orders/" + id.String(), "", user, nil, 200},
		{"get not found", "GET", "/v1/orders/" + uuid.NewString(), "", user, nil, 404},
		{"get bad uuid", "GET", "/v1/orders/nope", "", user, nil, 400},
		{"list", "GET", "/v1/orders/?limit=5&offset=2", "", user, nil, 200},
		{"cancel ok", "POST", "/v1/orders/" + id.String() + "/cancel", "", user, nil, 200},
		{"cancel bad transition", "POST", "/v1/orders/" + id.String() + "/cancel", "", user, domain.ErrInvalidTransition, 409},
		{"cancel conflict", "POST", "/v1/orders/" + id.String() + "/cancel", "", user, port.ErrConflict, 409},
		{"checkout ok", "POST", "/v1/orders/checkout", "", user, nil, 201},
		{"checkout empty cart", "POST", "/v1/orders/checkout", "", user, port.ErrEmptyCart, 422},
		{"checkout no cart", "POST", "/v1/orders/checkout", "", user, port.ErrNoActiveCart, 422},
		{"unexpected error hidden", "POST", "/v1/orders/checkout", "", user, context.DeadlineExceeded, 500},
		{"no identity", "GET", "/v1/orders/", "", "", nil, 401},
		{"malformed identity", "GET", "/v1/orders/", "", "not-a-uuid", nil, 401},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := &stubSvc{known: id, err: tt.err}
			code, body := do(t, newApp(svc), tt.method, tt.path, tt.body, tt.user)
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
				if code == 500 && strings.Contains(body, "deadline") {
					t.Fatalf("internal error leaked: %s", body)
				}
			}
		})
	}
}

func TestActorComesFromIdentityNotBody(t *testing.T) {
	svc := &stubSvc{}
	me, victim := uuid.New(), uuid.New()
	body := `{"total_amount":1,"created_by":"` + victim.String() + `","user_id":"` + victim.String() + `"}`
	if code, b := do(t, newApp(svc), "POST", "/v1/orders/", body, me.String()); code != 201 {
		t.Fatalf("%d %s", code, b)
	}
	if svc.gotActor != me {
		t.Fatalf("service saw actor %v, want header identity %v", svc.gotActor, me)
	}
}

func TestListEchoesPaging(t *testing.T) {
	svc := &stubSvc{}
	_, body := do(t, newApp(svc), "GET", "/v1/orders/?limit=5&offset=2", "", uuid.NewString())
	var p struct{ Limit, Offset int }
	if err := json.Unmarshal([]byte(body), &p); err != nil || p.Limit != 5 || p.Offset != 2 {
		t.Fatalf("body = %s", body)
	}
}
