package http

import (
	"github.com/gofiber/fiber/v3"
	"github.com/refactorroom/go-fiber-e-commerce/internal/adapters/http/web"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/storefront/order/domain"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/storefront/order/port"
)

// Details returns an order with billing, shipping and payment. It needs a handler built with NewStorefront.
func (h *Handler) Details(c fiber.Ctx) error {
	id, err := orderID(c)
	if err != nil {
		return err
	}
	out, err := h.storefront.Details(c.Context(), web.Actor(c), id)
	return web.Reply(c, 200, out, mapErr(err))
}

func (h *Handler) Pay(c fiber.Ctx) error {
	id, err := orderID(c)
	if err != nil {
		return err
	}
	return web.Input(c, func(in struct {
		Method string `json:"method"`
	}) error {
		out, err := h.storefront.Pay(c.Context(), actor(c), id, in.Method)
		return web.Reply(c, 200, out, mapErr(err))
	})
}

func (h *Handler) Ship(c fiber.Ctx) error {
	id, err := orderID(c)
	if err != nil {
		return err
	}
	return web.Input(c, func(in port.Fulfillment) error {
		out, err := h.storefront.Ship(c.Context(), web.Actor(c), id, in)
		return web.Reply(c, 200, out, mapErr(err))
	})
}

func (h *Handler) Deliver(c fiber.Ctx) error {
	id, err := orderID(c)
	if err != nil {
		return err
	}
	out, err := h.storefront.Deliver(c.Context(), web.Actor(c), id)
	return web.Reply(c, 200, out, mapErr(err))
}

func (h *Handler) StaffOrders(c fiber.Ctx) error {
	limit, offset := web.Page(c)
	out, err := h.storefront.StaffOrders(c.Context(), web.Actor(c), domain.Status(c.Query("status")), limit, offset)
	return web.Reply(c, 200, out, mapErr(err))
}
