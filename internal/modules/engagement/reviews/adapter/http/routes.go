package http

import (
	"github.com/gofiber/fiber/v3"
	"github.com/refactorroom/go-fiber-e-commerce/internal/adapters/http/middleware"
	"github.com/refactorroom/go-fiber-e-commerce/internal/adapters/http/route"
)

// Routes lists the review endpoints: one public read, per-route authenticated writes, and the
// /admin/reviews moderation group behind group-level authentication.
func (h *Handler) Routes() []route.Group {
	auth := func() []fiber.Handler { return []fiber.Handler{middleware.RequireUser()} }
	return []route.Group{
		{Routes: []route.Route{
			{Method: "GET", Path: "/products/:id/reviews", Handler: h.ProductReviews},
			{Method: "POST", Path: "/products/:id/reviews", Middleware: auth(), Handler: h.CreateProductReview},
			{Method: "POST", Path: "/orders/:id/shipping-review", Middleware: auth(), Handler: h.CreateShippingReview},
			{Method: "GET", Path: "/orders/:id/shipping-review", Middleware: auth(), Handler: h.ShippingReview},
		}},
		{Prefix: "/admin/reviews", Middleware: auth(), Routes: []route.Route{
			{Method: "GET", Path: "/:kind", Handler: h.Pending},
			{Method: "PUT", Path: "/:kind/:id/status", Handler: h.Moderate},
		}},
	}
}
