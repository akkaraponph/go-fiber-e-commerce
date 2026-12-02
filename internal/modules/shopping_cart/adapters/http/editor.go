package http

import (
	"github.com/gofiber/fiber/v3"
	"github.com/refactorroom/go-fiber-e-commerce/internal/adapters/web"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/shopping_cart/application/ports"
)

func registerEditor(g fiber.Router, s ports.Editor) {
	g.Get("/active", func(c fiber.Ctx) error {
		out, err := s.Active(c.Context(), actor(c))
		return web.Reply(c, 200, out, mapErr(err))
	})
	g.Put("/:id/items/:item", func(c fiber.Ctx) error {
		cart, err := web.ID(c, "id")
		if err != nil {
			return err
		}
		id, err := web.ID(c, "item")
		if err != nil {
			return err
		}
		return web.Input(c, func(in struct {
			Quantity int `json:"quantity"`
		}) error {
			out, err := s.SetQuantity(c.Context(), actor(c), cart, id, in.Quantity)
			return web.Reply(c, 200, out, mapErr(err))
		})
	})
	g.Delete("/:id/items/:item", func(c fiber.Ctx) error {
		cart, err := web.ID(c, "id")
		if err != nil {
			return err
		}
		id, err := web.ID(c, "item")
		if err != nil {
			return err
		}
		if err := s.RemoveItem(c.Context(), actor(c), cart, id); err != nil {
			return mapErr(err)
		}
		return c.SendStatus(204)
	})
}
