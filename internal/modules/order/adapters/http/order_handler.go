// Package http is the Fiber driving adapter for the order module.
package http

import (
	"errors"
	"strconv"

	"github.com/billowdev/go-fiber-e-commerce/internal/modules/order/application/ports"
	"github.com/billowdev/go-fiber-e-commerce/internal/modules/order/application/service"
	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
)

type OrderHandler struct{ svc ports.OrderService }

func NewOrderHandler(svc ports.OrderService) *OrderHandler { return &OrderHandler{svc: svc} }

func (h *OrderHandler) Register(r fiber.Router) {
	g := r.Group("/orders")
	g.Post("/", h.create)
	g.Get("/", h.list)
	g.Get("/:id", h.get)
}

func (h *OrderHandler) create(c fiber.Ctx) error {
	var in ports.CreateOrderInput
	if err := c.Bind().Body(&in); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}
	o, err := h.svc.Create(c.Context(), in)
	if err != nil {
		return mapErr(err)
	}
	return c.Status(fiber.StatusCreated).JSON(o)
}

func (h *OrderHandler) get(c fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid id")
	}
	o, err := h.svc.GetByID(c.Context(), id)
	if err != nil {
		return mapErr(err)
	}
	return c.JSON(o)
}

func (h *OrderHandler) list(c fiber.Ctx) error {
	limit, _ := strconv.Atoi(c.Query("limit", "20"))
	offset, _ := strconv.Atoi(c.Query("offset", "0"))
	page, err := h.svc.List(c.Context(), limit, offset)
	if err != nil {
		return mapErr(err)
	}
	return c.JSON(page)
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
