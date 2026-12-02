// Package http is the REST adapter for the marketing module: handler.go serves requests, routes.go maps paths.
package http

import (
	"github.com/gofiber/fiber/v3"
	"github.com/refactorroom/go-fiber-e-commerce/internal/adapters/http/web"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/engagement/marketing/domain"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/engagement/marketing/port"
)

// Handler serves the coupon administration endpoints.
type Handler struct{ svc port.Marketing }

func New(svc port.Marketing) *Handler { return &Handler{svc: svc} }

func (h *Handler) CreateCoupon(c fiber.Ctx) error {
	return web.Input(c, func(in domain.Coupon) error {
		out, err := h.svc.Create(c.Context(), web.Actor(c), in)
		return web.Reply(c, 201, out, err)
	})
}

func (h *Handler) ListCoupons(c fiber.Ctx) error {
	l, o := web.Page(c)
	out, err := h.svc.List(c.Context(), web.Actor(c), l, o)
	return web.Reply(c, 200, out, err)
}

func (h *Handler) ArchiveCoupon(c fiber.Ctx) error {
	id, err := web.ID(c, "id")
	if err != nil {
		return err
	}
	if err := h.svc.Archive(c.Context(), web.Actor(c), id); err != nil {
		return web.Error(err)
	}
	return c.SendStatus(204)
}
