package http

import (
	"github.com/gofiber/fiber/v3"
	"github.com/refactorroom/go-fiber-e-commerce/internal/adapters/http/middleware"
	"github.com/refactorroom/go-fiber-e-commerce/internal/adapters/web"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/order/application/ports"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/order/domain"
)

func registerStorefront(g fiber.Router, s ports.Storefront) {
	g.Get("/:id/details", func(c fiber.Ctx) error {
		id, err := orderID(c)
		if err != nil {
			return err
		}
		out, err := s.Details(c.Context(), web.Actor(c), id)
		return web.Reply(c, 200, out, mapErr(err))
	})
	g.Post("/:id/payments", func(c fiber.Ctx) error {
		id, err := orderID(c)
		if err != nil {
			return err
		}
		return web.Input(c, func(in struct {
			Method string `json:"method"`
		}) error {
			out, err := s.Pay(c.Context(), actor(c), id, in.Method)
			return web.Reply(c, 200, out, mapErr(err))
		})
	})
	g.Post("/:id/ship", func(c fiber.Ctx) error {
		id, err := orderID(c)
		if err != nil {
			return err
		}
		return web.Input(c, func(in ports.Fulfillment) error {
			out, err := s.Ship(c.Context(), web.Actor(c), id, in)
			return web.Reply(c, 200, out, mapErr(err))
		})
	})
	g.Post("/:id/deliver", func(c fiber.Ctx) error {
		id, err := orderID(c)
		if err != nil {
			return err
		}
		out, err := s.Deliver(c.Context(), web.Actor(c), id)
		return web.Reply(c, 200, out, mapErr(err))
	})
}

func registerStaffOrders(r fiber.Router, s ports.Storefront) {
	r.Get("/admin/orders", middleware.RequireUser(), func(c fiber.Ctx) error {
		limit, offset := web.Page(c)
		out, err := s.StaffOrders(c.Context(), web.Actor(c), domain.Status(c.Query("status")), limit, offset)
		return web.Reply(c, 200, out, mapErr(err))
	})
}
