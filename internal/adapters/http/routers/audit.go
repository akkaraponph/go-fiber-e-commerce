package routers

import (
	"github.com/gofiber/fiber/v3"
	"github.com/refactorroom/go-fiber-e-commerce/internal/adapters/http/handlers"
	"github.com/refactorroom/go-fiber-e-commerce/internal/adapters/http/middleware"
	"github.com/refactorroom/go-fiber-e-commerce/internal/adapters/http/route"
	commerceports "github.com/refactorroom/go-fiber-e-commerce/internal/application/ports/commerce"
)

// Audit is GET /admin/audit, behind per-route authentication.
func Audit(reader commerceports.AuditReader) route.Group {
	return route.Group{Routes: []route.Route{{
		Method: "GET", Path: "/admin/audit",
		Middleware: []fiber.Handler{middleware.RequireUser()}, Handler: handlers.Audit(reader),
	}}}
}
