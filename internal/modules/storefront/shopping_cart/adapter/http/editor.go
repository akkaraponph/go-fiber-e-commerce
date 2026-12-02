package http

import (
	"github.com/gofiber/fiber/v3"
	"github.com/refactorroom/go-fiber-e-commerce/internal/adapters/http/web"
)

// Active returns the caller's active cart. It needs a handler built with NewEditable.
func (h *Handler) Active(c fiber.Ctx) error {
	out, err := h.editor.Active(c.Context(), actor(c))
	return web.Reply(c, 200, out, mapErr(err))
}

func (h *Handler) SetQuantity(c fiber.Ctx) error {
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
		out, err := h.editor.SetQuantity(c.Context(), actor(c), cart, id, in.Quantity)
		return web.Reply(c, 200, out, mapErr(err))
	})
}

func (h *Handler) RemoveItem(c fiber.Ctx) error {
	cart, err := web.ID(c, "id")
	if err != nil {
		return err
	}
	id, err := web.ID(c, "item")
	if err != nil {
		return err
	}
	if err := h.editor.RemoveItem(c.Context(), actor(c), cart, id); err != nil {
		return mapErr(err)
	}
	return c.SendStatus(204)
}
