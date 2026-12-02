package http

import (
	"github.com/gofiber/fiber/v3"
	"github.com/refactorroom/go-fiber-e-commerce/internal/adapters/http/middleware"
	"github.com/refactorroom/go-fiber-e-commerce/internal/adapters/web"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/marketing/application/ports"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/marketing/domain"
)

func Register(r fiber.Router, s ports.Marketing) {
	g := r.Group("/admin/coupons", middleware.RequireUser())
	g.Post("/", func(c fiber.Ctx) error {
		return web.Input(c, func(in domain.Coupon) error {
			out, err := s.Create(c.Context(), web.Actor(c), in)
			return web.Reply(c, 201, out, err)
		})
	})
	g.Get("/", func(c fiber.Ctx) error {
		l, o := web.Page(c)
		out, err := s.List(c.Context(), web.Actor(c), l, o)
		return web.Reply(c, 200, out, err)
	})
	g.Delete("/:id", func(c fiber.Ctx) error {
		id, err := web.ID(c, "id")
		if err != nil {
			return err
		}
		if err := s.Archive(c.Context(), web.Actor(c), id); err != nil {
			return web.Error(err)
		}
		return c.SendStatus(204)
	})
}
