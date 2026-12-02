// Package handlers holds the shared-kernel REST handlers. They know nothing about paths; routers maps them.
package handlers

import (
	"context"

	"github.com/gofiber/fiber/v3"
	"github.com/refactorroom/go-fiber-e-commerce/internal/adapters"
	"github.com/refactorroom/go-fiber-e-commerce/internal/shared/helpers"
	commerce "github.com/refactorroom/go-fiber-e-commerce/internal/application/domain/commerce"
)

// Health answers 200 {"status":"ok","version":...} when ping succeeds and 503 otherwise.
func Health(ping func(context.Context) error) fiber.Handler {
	return func(c fiber.Ctx) error {
		if err := ping(c.Context()); err != nil {
			return helpers.Error(commerce.ErrUnavailable)
		}
		return c.JSON(fiber.Map{"status": "ok", "version": adapters.Version()})
	}
}
