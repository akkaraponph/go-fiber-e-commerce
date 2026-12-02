// Package http is the REST adapter for the shopping-cart module: handler.go and editor.go serve requests, routes.go maps paths.
package http

import (
	"errors"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/refactorroom/go-fiber-e-commerce/internal/adapters/http/middleware"
	"github.com/refactorroom/go-fiber-e-commerce/internal/shared/helpers"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/storefront/shopping_cart/application"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/storefront/shopping_cart/port"
)

// Handler serves the cart endpoints. The editor endpoints are served only when built with NewEditable.
type Handler struct {
	svc    port.CartService
	editor port.Editor
}

func New(svc port.CartService) *Handler { return &Handler{svc: svc} }

func NewEditable(svc port.EditableCartService) *Handler { return &Handler{svc: svc, editor: svc} }

func actor(c fiber.Ctx) uuid.UUID {
	id, _ := middleware.UserID(c)
	return id
}

func (h *Handler) Create(c fiber.Ctx) error {
	cart, err := h.svc.Create(c.Context(), actor(c))
	if err != nil {
		return mapErr(err)
	}
	return c.Status(fiber.StatusCreated).JSON(cart)
}

func (h *Handler) Get(c fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid id")
	}
	cart, err := h.svc.GetByID(c.Context(), actor(c), id)
	if err != nil {
		return mapErr(err)
	}
	return c.JSON(cart)
}

func (h *Handler) AddItem(c fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid id")
	}
	var in port.AddItemInput
	if err := c.Bind().Body(&in); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}
	item, err := h.svc.AddItem(c.Context(), actor(c), id, in)
	if err != nil {
		return mapErr(err)
	}
	return c.Status(fiber.StatusCreated).JSON(item)
}

func mapErr(err error) error {
	switch {
	case errors.Is(err, port.ErrNotFound):
		return fiber.NewError(fiber.StatusNotFound, err.Error())
	case errors.Is(err, application.ErrInvalidInput):
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	case errors.Is(err, port.ErrNotActive):
		return fiber.NewError(fiber.StatusConflict, err.Error())
	default:
		return helpers.Error(err)
	}
}
