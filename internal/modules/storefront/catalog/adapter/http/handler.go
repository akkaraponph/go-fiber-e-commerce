// Package http is the REST adapter for the catalog module: handler.go serves requests, routes.go maps paths.
package http

import (
	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/refactorroom/go-fiber-e-commerce/internal/shared/helpers"
	"github.com/refactorroom/go-fiber-e-commerce/internal/application/domain/commerce"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/storefront/catalog/domain"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/storefront/catalog/port"
)

// Handler serves the catalog endpoints on top of the catalog use cases.
type Handler struct{ svc port.Catalog }

func New(svc port.Catalog) *Handler { return &Handler{svc: svc} }

func (h *Handler) Categories(c fiber.Ctx) error {
	l, o := helpers.Page(c)
	rows, err := h.svc.Categories(c.Context(), l, o)
	return helpers.Reply(c, 200, rows, err)
}

func (h *Handler) CreateCategory(c fiber.Ctx) error {
	return helpers.Input(c, func(in struct {
		Name string `json:"name"`
	}) error {
		out, err := h.svc.CreateCategory(c.Context(), helpers.Actor(c), in.Name)
		return helpers.Reply(c, 201, out, err)
	})
}

func (h *Handler) Products(c fiber.Ctx) error {
	var cat uuid.UUID
	if q := c.Query("category_id"); q != "" {
		var err error
		cat, err = uuid.Parse(q)
		if err != nil || cat == uuid.Nil {
			return helpers.Error(commerce.ErrInvalid)
		}
	}
	l, o := helpers.Page(c)
	rows, err := h.svc.Products(c.Context(), cat, l, o)
	return helpers.Reply(c, 200, rows, err)
}

func (h *Handler) Product(c fiber.Ctx) error {
	id, err := helpers.ID(c, "id")
	if err != nil {
		return err
	}
	out, err := h.svc.Get(c.Context(), id)
	return helpers.Reply(c, 200, out, err)
}

func (h *Handler) CreateProduct(c fiber.Ctx) error {
	return helpers.Input(c, func(in port.ProductInput) error {
		out, err := h.svc.Create(c.Context(), helpers.Actor(c), in)
		return helpers.Reply(c, 201, out, err)
	})
}

func (h *Handler) UpdateProduct(c fiber.Ctx) error {
	id, err := helpers.ID(c, "id")
	if err != nil {
		return err
	}
	return helpers.Input(c, func(in port.ProductInput) error {
		out, err := h.svc.Update(c.Context(), helpers.Actor(c), id, in)
		return helpers.Reply(c, 200, out, err)
	})
}

func (h *Handler) ArchiveProduct(c fiber.Ctx) error {
	id, err := helpers.ID(c, "id")
	if err != nil {
		return err
	}
	if err := h.svc.Archive(c.Context(), helpers.Actor(c), id); err != nil {
		return helpers.Error(err)
	}
	return c.SendStatus(204)
}

func (h *Handler) AddImage(c fiber.Ctx) error {
	id, err := helpers.ID(c, "id")
	if err != nil {
		return err
	}
	return helpers.Input(c, func(in domain.Image) error {
		out, err := h.svc.AddImage(c.Context(), helpers.Actor(c), id, in)
		return helpers.Reply(c, 201, out, err)
	})
}

func (h *Handler) AddVariant(c fiber.Ctx) error {
	id, err := helpers.ID(c, "id")
	if err != nil {
		return err
	}
	return helpers.Input(c, func(in domain.Variant) error {
		out, err := h.svc.AddVariant(c.Context(), helpers.Actor(c), id, in)
		return helpers.Reply(c, 201, out, err)
	})
}

func (h *Handler) AdjustInventory(c fiber.Ctx) error {
	id, err := helpers.ID(c, "id")
	if err != nil {
		return err
	}
	return helpers.Input(c, func(in struct {
		Delta int64 `json:"delta"`
	}) error {
		out, err := h.svc.Adjust(c.Context(), helpers.Actor(c), id, in.Delta)
		return helpers.Reply(c, 200, out, err)
	})
}
