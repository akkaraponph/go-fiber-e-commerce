package helpers

import (
	"errors"
	"strconv"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/refactorroom/go-fiber-e-commerce/internal/adapters/http/middleware"
	"github.com/refactorroom/go-fiber-e-commerce/internal/application/domain/commerce"
)

func Error(err error) error {
	switch {
	case errors.Is(err, commerce.ErrInvalid):
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	case errors.Is(err, commerce.ErrMissing):
		return fiber.NewError(fiber.StatusNotFound, err.Error())
	case errors.Is(err, commerce.ErrConflict):
		return fiber.NewError(fiber.StatusConflict, err.Error())
	case errors.Is(err, commerce.ErrDenied):
		return fiber.NewError(fiber.StatusForbidden, err.Error())
	case errors.Is(err, commerce.ErrUnauthorized):
		return fiber.NewError(fiber.StatusUnauthorized, err.Error())
	case errors.Is(err, commerce.ErrUnavailable):
		return fiber.NewError(fiber.StatusServiceUnavailable, err.Error())
	default:
		return err
	}
}

func ID(c fiber.Ctx, name string) (uuid.UUID, error) {
	id, err := uuid.Parse(c.Params(name))
	if err != nil || id == uuid.Nil {
		return uuid.Nil, Error(commerce.ErrInvalid)
	}
	return id, nil
}

func Reply[T any](c fiber.Ctx, code int, result T, err error) error {
	if err != nil {
		return Error(err)
	}
	return c.Status(code).JSON(result)
}

func Input[T any](c fiber.Ctx, fn func(T) error) error {
	var in T
	if err := c.Bind().JSON(&in); err != nil {
		return Error(commerce.ErrInvalid)
	}
	return fn(in)
}

func Page(c fiber.Ctx) (limit, offset int) {
	limit, _ = strconv.Atoi(c.Query("limit", "20"))
	offset, _ = strconv.Atoi(c.Query("offset", "0"))
	if limit < 1 || limit > 100 {
		limit = 20
	}
	return limit, max(offset, 0)
}

func Actor(c fiber.Ctx) commerce.Actor {
	return middleware.CurrentActor(c)
}
