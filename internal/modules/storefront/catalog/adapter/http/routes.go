package http

import (
	"github.com/gofiber/fiber/v3"
	"github.com/refactorroom/go-fiber-e-commerce/internal/adapters/http/middleware"
	"github.com/refactorroom/go-fiber-e-commerce/internal/adapters/http/route"
)

// Routes lists the catalog endpoints in registration order. Writes carry per-route authentication.
func (h *Handler) Routes() []route.Group {
	auth := func() []fiber.Handler { return []fiber.Handler{middleware.RequireUser()} }
	return []route.Group{{Routes: []route.Route{
		{Method: "GET", Path: "/categories", Handler: h.Categories},
		{Method: "POST", Path: "/categories", Middleware: auth(), Handler: h.CreateCategory},
		{Method: "GET", Path: "/products", Handler: h.Products},
		{Method: "GET", Path: "/products/:id", Handler: h.Product},
		{Method: "POST", Path: "/products", Middleware: auth(), Handler: h.CreateProduct},
		{Method: "PUT", Path: "/products/:id", Middleware: auth(), Handler: h.UpdateProduct},
		{Method: "DELETE", Path: "/products/:id", Middleware: auth(), Handler: h.ArchiveProduct},
		{Method: "POST", Path: "/products/:id/images", Middleware: auth(), Handler: h.AddImage},
		{Method: "POST", Path: "/products/:id/variants", Middleware: auth(), Handler: h.AddVariant},
		{Method: "POST", Path: "/products/:id/inventory/adjustments", Middleware: auth(), Handler: h.AdjustInventory},
	}}}
}
