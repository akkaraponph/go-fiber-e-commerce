// Package http is the Fiber driving adapter for the shopping-cart module.
package http

import (
	"errors"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/refactorroom/go-fiber-e-commerce/internal/adapters/http/middleware"
	"github.com/refactorroom/go-fiber-e-commerce/internal/adapters/web"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/shopping_cart/application/ports"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/shopping_cart/application/service"
)

type CartHandler struct{ svc ports.CartService }

func NewCartHandler(svc ports.CartService) *CartHandler { return &CartHandler{svc: svc} }

func (h *CartHandler) Register(r fiber.Router) {
	g := r.Group("/carts", middleware.RequireUser())
	g.Post("/", h.create)
	if editor, ok := h.svc.(ports.Editor); ok {
		registerEditor(g, editor)
	}
	g.Get("/:id", h.get)
	g.Post("/:id/items", h.addItem)
}

func actor(c fiber.Ctx) uuid.UUID {
	id, _ := middleware.UserID(c)
	return id
}

func (h *CartHandler) create(c fiber.Ctx) error {
	cart, err := h.svc.Create(c.Context(), actor(c))
	if err != nil {
		return mapErr(err)
	}
	return c.Status(fiber.StatusCreated).JSON(cart)
}

func (h *CartHandler) get(c fiber.Ctx) error {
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

func (h *CartHandler) addItem(c fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid id")
	}
	var in ports.AddItemInput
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
	case errors.Is(err, ports.ErrNotFound):
		return fiber.NewError(fiber.StatusNotFound, err.Error())
	case errors.Is(err, service.ErrInvalidInput):
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	case errors.Is(err, ports.ErrNotActive):
		return fiber.NewError(fiber.StatusConflict, err.Error())
	default:
		return web.Error(err)
	}
}
