package handlers

import (
	"github.com/gofiber/fiber/v3"
	"github.com/refactorroom/go-fiber-e-commerce/internal/shared/helpers"
	commerceports "github.com/refactorroom/go-fiber-e-commerce/internal/application/ports/commerce"
	commerceservice "github.com/refactorroom/go-fiber-e-commerce/internal/application/services/commerce"
)

// Audit lists audit entries for the caller. ListAudit requires the audit:read permission before reading.
func Audit(reader commerceports.AuditReader) fiber.Handler {
	return func(c fiber.Ctx) error {
		limit, offset := helpers.Page(c)
		rows, err := commerceservice.ListAudit(c.Context(), reader, helpers.Actor(c), limit, offset)
		return helpers.Reply(c, 200, rows, err)
	}
}
