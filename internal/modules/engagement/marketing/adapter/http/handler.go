// Package http is the REST adapter for the marketing module: handler.go serves requests, routes.go maps paths.
package http

import (
	"github.com/gofiber/fiber/v3"
	"github.com/refactorroom/go-fiber-e-commerce/internal/shared/helpers"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/engagement/marketing/domain"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/engagement/marketing/port"
)

// Handler serves the coupon administration endpoints.
type Handler struct{ svc port.Marketing }

func New(svc port.Marketing) *Handler { return &Handler{svc: svc} }

func (h *Handler) CreateCoupon(c fiber.Ctx) error {
	return helpers.Input(c, func(in domain.Coupon) error {
		out, err := h.svc.Create(c.Context(), helpers.Actor(c), in)
		return helpers.Reply(c, 201, out, err)
	})
}

func (h *Handler) ListCoupons(c fiber.Ctx) error {
	l, o := helpers.Page(c)
	out, err := h.svc.List(c.Context(), helpers.Actor(c), l, o)
	return helpers.Reply(c, 200, out, err)
}

func (h *Handler) ArchiveCoupon(c fiber.Ctx) error {
	id, err := helpers.ID(c, "id")
	if err != nil {
		return err
	}
	if err := h.svc.Archive(c.Context(), helpers.Actor(c), id); err != nil {
		return helpers.Error(err)
	}
	return c.SendStatus(204)
}
