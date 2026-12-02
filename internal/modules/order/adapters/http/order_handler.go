// Package http is the Fiber driving adapter for the order module.
package http

import (
	"errors"
	"strconv"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/refactorroom/go-fiber-e-commerce/internal/adapters/http/middleware"
	"github.com/refactorroom/go-fiber-e-commerce/internal/adapters/web"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/order/application/ports"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/order/application/service"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/order/domain"
)

type OrderHandler struct{ svc ports.OrderService }

func NewOrderHandler(svc ports.OrderService) *OrderHandler { return &OrderHandler{svc: svc} }

func (h *OrderHandler) Register(r fiber.Router) {
	g := r.Group("/orders", middleware.RequireUser())
	g.Post("/", h.create)
	g.Get("/", h.list)
	g.Post("/checkout", h.checkout)
	g.Get("/:id", h.get)
	g.Post("/:id/cancel", h.cancel)
	if storefront, ok := h.svc.(ports.Storefront); ok {
		registerStorefront(g, storefront)
		registerStaffOrders(r, storefront)
	}
}

func actor(c fiber.Ctx) uuid.UUID {
	id, _ := middleware.UserID(c)
	return id
}

func orderID(c fiber.Ctx) (uuid.UUID, error) {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return uuid.Nil, fiber.NewError(fiber.StatusBadRequest, "invalid id")
	}
	return id, nil
}

func (h *OrderHandler) create(c fiber.Ctx) error {
	var in ports.CreateOrderInput
	if err := c.Bind().Body(&in); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}
	o, err := h.svc.Create(c.Context(), actor(c), in)
	if err != nil {
		return mapErr(err)
	}
	return c.Status(fiber.StatusCreated).JSON(o)
}

func (h *OrderHandler) checkout(c fiber.Ctx) error {
	if storefront, ok := h.svc.(ports.Storefront); ok && len(c.Body()) > 0 {
		return web.Input(c, func(in ports.CheckoutOptions) error {
			o, err := storefront.CheckoutWithDetails(c.Context(), actor(c), in)
			if err != nil {
				return mapErr(err)
			}
			return c.Status(201).JSON(o)
		})
	}
	o, err := h.svc.Checkout(c.Context(), actor(c))
	if err != nil {
		return mapErr(err)
	}
	return c.Status(fiber.StatusCreated).JSON(o)
}

func (h *OrderHandler) get(c fiber.Ctx) error {
	id, err := orderID(c)
	if err != nil {
		return err
	}
	o, err := h.svc.GetByID(c.Context(), actor(c), id)
	if err != nil {
		return mapErr(err)
	}
	return c.JSON(o)
}

func (h *OrderHandler) cancel(c fiber.Ctx) error {
	id, err := orderID(c)
	if err != nil {
		return err
	}
	o, err := h.svc.Cancel(c.Context(), actor(c), id)
	if err != nil {
		return mapErr(err)
	}
	return c.JSON(o)
}

func (h *OrderHandler) list(c fiber.Ctx) error {
	limit, _ := strconv.Atoi(c.Query("limit", "20"))
	offset, _ := strconv.Atoi(c.Query("offset", "0"))
	page, err := h.svc.List(c.Context(), actor(c), limit, offset)
	if err != nil {
		return mapErr(err)
	}
	return c.JSON(page)
}

func mapErr(err error) error {
	switch {
	case errors.Is(err, ports.ErrNotFound):
		return fiber.NewError(fiber.StatusNotFound, err.Error())
	case errors.Is(err, service.ErrInvalidInput), errors.Is(err, domain.ErrInvalidLine):
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	case errors.Is(err, domain.ErrInvalidTransition), errors.Is(err, ports.ErrConflict):
		return fiber.NewError(fiber.StatusConflict, err.Error())
	case errors.Is(err, ports.ErrEmptyCart), errors.Is(err, ports.ErrNoActiveCart):
		return fiber.NewError(fiber.StatusUnprocessableEntity, err.Error())
	default:
		return web.Error(err)
	}
}
