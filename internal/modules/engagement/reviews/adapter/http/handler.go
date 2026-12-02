// Package http is the REST adapter for the reviews module: handler.go serves requests, routes.go maps paths.
package http

import (
	"github.com/gofiber/fiber/v3"
	"github.com/refactorroom/go-fiber-e-commerce/internal/shared/helpers"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/engagement/reviews/domain"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/engagement/reviews/port"
)

// Handler serves the review endpoints.
type Handler struct{ svc port.Reviews }

func New(svc port.Reviews) *Handler { return &Handler{svc: svc} }

func (h *Handler) ProductReviews(c fiber.Ctx) error {
	id, err := helpers.ID(c, "id")
	if err != nil {
		return err
	}
	l, o := helpers.Page(c)
	out, err := h.svc.Product(c.Context(), id, l, o)
	return helpers.Reply(c, 200, out, err)
}

func (h *Handler) CreateProductReview(c fiber.Ctx) error { return h.create(c, domain.Product) }

func (h *Handler) CreateShippingReview(c fiber.Ctx) error { return h.create(c, domain.Shipping) }

func (h *Handler) ShippingReview(c fiber.Ctx) error {
	id, err := helpers.ID(c, "id")
	if err != nil {
		return err
	}
	out, err := h.svc.Shipping(c.Context(), helpers.Actor(c).ID, id)
	return helpers.Reply(c, 200, out, err)
}

func (h *Handler) Pending(c fiber.Ctx) error {
	l, o := helpers.Page(c)
	out, err := h.svc.Pending(c.Context(), helpers.Actor(c), domain.Kind(c.Params("kind")), l, o)
	return helpers.Reply(c, 200, out, err)
}

func (h *Handler) Moderate(c fiber.Ctx) error {
	id, err := helpers.ID(c, "id")
	if err != nil {
		return err
	}
	return helpers.Input(c, func(in struct {
		Status string `json:"status"`
	}) error {
		out, err := h.svc.Moderate(c.Context(), helpers.Actor(c), domain.Kind(c.Params("kind")), id, in.Status)
		return helpers.Reply(c, 200, out, err)
	})
}

func (h *Handler) create(c fiber.Ctx, kind domain.Kind) error {
	id, err := helpers.ID(c, "id")
	if err != nil {
		return err
	}
	return helpers.Input(c, func(in port.Input) error {
		out, err := h.svc.Create(c.Context(), kind, helpers.Actor(c).ID, id, in)
		return helpers.Reply(c, 201, out, err)
	})
}
