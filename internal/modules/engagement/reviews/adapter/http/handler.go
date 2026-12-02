// Package http is the REST adapter for the reviews module: handler.go serves requests, routes.go maps paths.
package http

import (
	"github.com/gofiber/fiber/v3"
	"github.com/refactorroom/go-fiber-e-commerce/internal/adapters/http/web"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/engagement/reviews/domain"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/engagement/reviews/port"
)

// Handler serves the review endpoints.
type Handler struct{ svc port.Reviews }

func New(svc port.Reviews) *Handler { return &Handler{svc: svc} }

func (h *Handler) ProductReviews(c fiber.Ctx) error {
	id, err := web.ID(c, "id")
	if err != nil {
		return err
	}
	l, o := web.Page(c)
	out, err := h.svc.Product(c.Context(), id, l, o)
	return web.Reply(c, 200, out, err)
}

func (h *Handler) CreateProductReview(c fiber.Ctx) error { return h.create(c, domain.Product) }

func (h *Handler) CreateShippingReview(c fiber.Ctx) error { return h.create(c, domain.Shipping) }

func (h *Handler) ShippingReview(c fiber.Ctx) error {
	id, err := web.ID(c, "id")
	if err != nil {
		return err
	}
	out, err := h.svc.Shipping(c.Context(), web.Actor(c).ID, id)
	return web.Reply(c, 200, out, err)
}

func (h *Handler) Pending(c fiber.Ctx) error {
	l, o := web.Page(c)
	out, err := h.svc.Pending(c.Context(), web.Actor(c), domain.Kind(c.Params("kind")), l, o)
	return web.Reply(c, 200, out, err)
}

func (h *Handler) Moderate(c fiber.Ctx) error {
	id, err := web.ID(c, "id")
	if err != nil {
		return err
	}
	return web.Input(c, func(in struct {
		Status string `json:"status"`
	}) error {
		out, err := h.svc.Moderate(c.Context(), web.Actor(c), domain.Kind(c.Params("kind")), id, in.Status)
		return web.Reply(c, 200, out, err)
	})
}

func (h *Handler) create(c fiber.Ctx, kind domain.Kind) error {
	id, err := web.ID(c, "id")
	if err != nil {
		return err
	}
	return web.Input(c, func(in port.Input) error {
		out, err := h.svc.Create(c.Context(), kind, web.Actor(c).ID, id, in)
		return web.Reply(c, 201, out, err)
	})
}
