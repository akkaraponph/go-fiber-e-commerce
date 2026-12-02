// Package http is the Fiber driving adapter for the shopping-cart module.
package http

import (
	"errors"

	"github.com/billowdev/go-fiber-e-commerce/internal/modules/shopping_cart/application/ports"
	"github.com/billowdev/go-fiber-e-commerce/internal/modules/shopping_cart/application/service"
	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
)

type CartHandler struct{ svc ports.CartService }

func NewCartHandler(svc ports.CartService) *CartHandler { return &CartHandler{svc: svc} }

func (h *CartHandler) Register(r fiber.Router) {
	g := r.Group("/carts")
	g.Post("/", h.create)
	g.Get("/:id", h.get)
	g.Post("/:id/items", h.addItem)
}

func (h *CartHandler) create(c fiber.Ctx) error {
	var in struct {
		UserID uuid.UUID `json:"user_id"`
	}
	if err := c.Bind().Body(&in); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}
	cart, err := h.svc.Create(c.Context(), in.UserID)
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
	cart, err := h.svc.GetByID(c.Context(), id)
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
	item, err := h.svc.AddItem(c.Context(), id, in)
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
	default:
		return err
	}
}
