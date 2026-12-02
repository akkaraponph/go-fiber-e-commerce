package http_test

import (
	"context"
	"fmt"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	httpadapter "github.com/refactorroom/go-fiber-e-commerce/internal/modules/engagement/reviews/adapter/http"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/engagement/reviews/domain"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/engagement/reviews/port"
)

type stub struct {
	port.Reviews
	product       uuid.UUID
	limit, offset int
}

func (s *stub) Product(_ context.Context, id uuid.UUID, limit, offset int) ([]domain.Review, error) {
	s.product, s.limit, s.offset = id, limit, offset
	return nil, nil
}

func TestRoutesTable(t *testing.T) {
	var got []string
	for _, g := range httpadapter.New(&stub{}).Routes() {
		for _, r := range g.Routes {
			got = append(got, fmt.Sprintf("%s %s%s mw=%d gmw=%d", r.Method, g.Prefix, r.Path, len(r.Middleware), len(g.Middleware)))
		}
	}
	want := []string{
		"GET /products/:id/reviews mw=0 gmw=0", "POST /products/:id/reviews mw=1 gmw=0",
		"POST /orders/:id/shipping-review mw=1 gmw=0", "GET /orders/:id/shipping-review mw=1 gmw=0",
		"GET /admin/reviews/:kind mw=0 gmw=1", "PUT /admin/reviews/:kind/:id/status mw=0 gmw=1",
	}
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Fatalf("routes\n got %v\nwant %v", got, want)
	}
}

func TestHandlerWithoutRouterRejectsBadID(t *testing.T) {
	s := &stub{}
	app := fiber.New(fiber.Config{ErrorHandler: func(c fiber.Ctx, err error) error {
		if fe, ok := err.(*fiber.Error); ok {
			return c.SendStatus(fe.Code)
		}
		return c.SendStatus(500)
	}})
	app.Get("/p/:id", httpadapter.New(s).ProductReviews)
	res, _ := app.Test(httptest.NewRequest("GET", "/p/nope", nil))
	if res.StatusCode != 400 || s.product != uuid.Nil {
		t.Fatalf("status %d, service called with %v", res.StatusCode, s.product)
	}
	id := uuid.New()
	res, _ = app.Test(httptest.NewRequest("GET", "/p/"+id.String()+"?limit=3", nil))
	if res.StatusCode != 200 || s.product != id || s.limit != 3 {
		t.Fatalf("status %d product %v limit %d", res.StatusCode, s.product, s.limit)
	}
}
