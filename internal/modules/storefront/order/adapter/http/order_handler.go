// Package http is the REST adapter for the order module: order_handler.go and storefront.go serve requests, routes.go maps paths.
package http

import (
	"errors"
	"strconv"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/refactorroom/go-fiber-e-commerce/internal/adapters/http/middleware"
	"github.com/refactorroom/go-fiber-e-commerce/internal/shared/helpers"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/storefront/order/application"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/storefront/order/domain"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/storefront/order/port"
)

// Handler serves the order endpoints. The storefront endpoints, and the body-aware checkout, are
// served only when built with NewStorefront.
type Handler struct {
	svc        port.OrderService
	storefront port.Storefront
}

func New(svc port.OrderService) *Handler { return &Handler{svc: svc} }

func NewStorefront(svc port.Storefront) *Handler { return &Handler{svc: svc, storefront: svc} }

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

func (h *Handler) Create(c fiber.Ctx) error {
	var in port.CreateOrderInput
	if err := c.Bind().Body(&in); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}
	o, err := h.svc.Create(c.Context(), actor(c), in)
	if err != nil {
		return mapErr(err)
	}
	return c.Status(fiber.StatusCreated).JSON(o)
}

func (h *Handler) Checkout(c fiber.Ctx) error {
	if h.storefront != nil && len(c.Body()) > 0 {
		return helpers.Input(c, func(in port.CheckoutOptions) error {
			o, err := h.storefront.CheckoutWithDetails(c.Context(), actor(c), in)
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

func (h *Handler) Get(c fiber.Ctx) error {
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

func (h *Handler) Cancel(c fiber.Ctx) error {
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

func (h *Handler) List(c fiber.Ctx) error {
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
	case errors.Is(err, port.ErrNotFound):
		return fiber.NewError(fiber.StatusNotFound, err.Error())
	case errors.Is(err, application.ErrInvalidInput), errors.Is(err, domain.ErrInvalidLine):
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	case errors.Is(err, domain.ErrInvalidTransition), errors.Is(err, port.ErrConflict):
		return fiber.NewError(fiber.StatusConflict, err.Error())
	case errors.Is(err, port.ErrEmptyCart), errors.Is(err, port.ErrNoActiveCart):
		return fiber.NewError(fiber.StatusUnprocessableEntity, err.Error())
	default:
		return helpers.Error(err)
	}
}
