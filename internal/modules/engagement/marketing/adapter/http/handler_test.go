package http_test

import (
	"context"
	"fmt"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/refactorroom/go-fiber-e-commerce/internal/adapters/http/middleware"
	"github.com/refactorroom/go-fiber-e-commerce/internal/application/domain/commerce"
	httpadapter "github.com/refactorroom/go-fiber-e-commerce/internal/modules/engagement/marketing/adapter/http"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/engagement/marketing/domain"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/engagement/marketing/port"
)

type stub struct {
	port.Marketing
	actor         commerce.Actor
	limit, offset int
}

func (s *stub) List(_ context.Context, a commerce.Actor, limit, offset int) ([]domain.Coupon, error) {
	s.actor, s.limit, s.offset = a, limit, offset
	return nil, nil
}

func TestRoutesTable(t *testing.T) {
	groups := httpadapter.New(&stub{}).Routes()
	if len(groups) != 1 || groups[0].Prefix != "/admin/coupons" || len(groups[0].Middleware) != 1 {
		t.Fatalf("groups = %+v", groups)
	}
	var got []string
	for _, r := range groups[0].Routes {
		got = append(got, fmt.Sprintf("%s %s mw=%d", r.Method, r.Path, len(r.Middleware)))
	}
	want := []string{"POST / mw=0", "GET / mw=0", "DELETE /:id mw=0"}
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Fatalf("routes %v, want %v", got, want)
	}
}

func TestHandlerWithoutRouterUsesCallerActor(t *testing.T) {
	s, user := &stub{}, uuid.New()
	app := fiber.New()
	app.Use(func(c fiber.Ctx) error { middleware.SetActor(c, commerce.Actor{ID: user}); return c.Next() })
	app.Get("/x", httpadapter.New(s).ListCoupons)
	res, err := app.Test(httptest.NewRequest("GET", "/x?limit=7&offset=1", nil))
	if err != nil || res.StatusCode != 200 || s.actor.ID != user || s.limit != 7 || s.offset != 1 {
		t.Fatalf("res %v err %v actor %v limit %d offset %d", res, err, s.actor.ID, s.limit, s.offset)
	}
}
