package http

import (
	"github.com/gofiber/fiber/v3"
	"github.com/refactorroom/go-fiber-e-commerce/internal/shared/helpers"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/storefront/order/domain"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/storefront/order/port"
)

// Details returns an order with billing, shipping and payment. It needs a handler built with NewStorefront.
func (h *Handler) Details(c fiber.Ctx) error {
	id, err := orderID(c)
	if err != nil {
		return err
	}
	out, err := h.storefront.Details(c.Context(), helpers.Actor(c), id)
	return helpers.Reply(c, 200, out, mapErr(err))
}

func (h *Handler) Pay(c fiber.Ctx) error {
	id, err := orderID(c)
	if err != nil {
		return err
	}
	return helpers.Input(c, func(in struct {
		Method string `json:"method"`
	}) error {
		out, err := h.storefront.Pay(c.Context(), actor(c), id, in.Method)
		return helpers.Reply(c, 200, out, mapErr(err))
	})
}

func (h *Handler) Ship(c fiber.Ctx) error {
	id, err := orderID(c)
	if err != nil {
		return err
	}
	return helpers.Input(c, func(in port.Fulfillment) error {
		out, err := h.storefront.Ship(c.Context(), helpers.Actor(c), id, in)
		return helpers.Reply(c, 200, out, mapErr(err))
	})
}

func (h *Handler) Deliver(c fiber.Ctx) error {
	id, err := orderID(c)
	if err != nil {
		return err
	}
	out, err := h.storefront.Deliver(c.Context(), helpers.Actor(c), id)
	return helpers.Reply(c, 200, out, mapErr(err))
}

func (h *Handler) StaffOrders(c fiber.Ctx) error {
	limit, offset := helpers.Page(c)
	out, err := h.storefront.StaffOrders(c.Context(), helpers.Actor(c), domain.Status(c.Query("status")), limit, offset)
	return helpers.Reply(c, 200, out, mapErr(err))
}
