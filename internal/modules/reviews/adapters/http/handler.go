package http

import (
	"github.com/gofiber/fiber/v3"
	"github.com/refactorroom/go-fiber-e-commerce/internal/adapters/http/middleware"
	"github.com/refactorroom/go-fiber-e-commerce/internal/adapters/web"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/reviews/application/ports"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/reviews/domain"
)

func Register(r fiber.Router, s ports.Reviews) {
	r.Get("/products/:id/reviews", func(c fiber.Ctx) error {
		id, err := web.ID(c, "id")
		if err != nil {
			return err
		}
		l, o := web.Page(c)
		out, err := s.Product(c.Context(), id, l, o)
		return web.Reply(c, 200, out, err)
	})
	r.Post("/products/:id/reviews", middleware.RequireUser(), create(s, domain.Product))
	r.Post("/orders/:id/shipping-review", middleware.RequireUser(), create(s, domain.Shipping))
	r.Get("/orders/:id/shipping-review", middleware.RequireUser(), func(c fiber.Ctx) error {
		id, err := web.ID(c, "id")
		if err != nil {
			return err
		}
		out, err := s.Shipping(c.Context(), web.Actor(c).ID, id)
		return web.Reply(c, 200, out, err)
	})
	group := r.Group("/admin/reviews", middleware.RequireUser())
	group.Get("/:kind", func(c fiber.Ctx) error {
		l, o := web.Page(c)
		out, err := s.Pending(c.Context(), web.Actor(c), domain.Kind(c.Params("kind")), l, o)
		return web.Reply(c, 200, out, err)
	})
	group.Put("/:kind/:id/status", func(c fiber.Ctx) error {
		id, err := web.ID(c, "id")
		if err != nil {
			return err
		}
		return web.Input(c, func(in struct {
			Status string `json:"status"`
		}) error {
			out, err := s.Moderate(c.Context(), web.Actor(c), domain.Kind(c.Params("kind")), id, in.Status)
			return web.Reply(c, 200, out, err)
		})
	})
}
func create(s ports.Reviews, k domain.Kind) fiber.Handler {
	return func(c fiber.Ctx) error {
		id, err := web.ID(c, "id")
		if err != nil {
			return err
		}
		return web.Input(c, func(in ports.Input) error {
			out, err := s.Create(c.Context(), k, web.Actor(c).ID, id, in)
			return web.Reply(c, 201, out, err)
		})
	}
}
