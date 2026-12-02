package http

import (
	"github.com/gofiber/fiber/v3"
	"github.com/refactorroom/go-fiber-e-commerce/internal/adapters/http/middleware"
	"github.com/refactorroom/go-fiber-e-commerce/internal/adapters/http/route"
)

// Routes lists the order endpoints. /orders is behind group-level authentication, with the static
// /checkout listed before /:id. Storefront endpoints and GET /admin/orders appear only for a
// storefront handler.
func (h *Handler) Routes() []route.Group {
	routes := []route.Route{
		{Method: "POST", Path: "/", Handler: h.Create},
		{Method: "GET", Path: "/", Handler: h.List},
		{Method: "POST", Path: "/checkout", Handler: h.Checkout},
		{Method: "GET", Path: "/:id", Handler: h.Get},
		{Method: "POST", Path: "/:id/cancel", Handler: h.Cancel},
	}
	groups := []route.Group{{Prefix: "/orders", Middleware: []fiber.Handler{middleware.RequireUser()}, Routes: routes}}
	if h.storefront == nil {
		return groups
	}
	groups[0].Routes = append(groups[0].Routes,
		route.Route{Method: "GET", Path: "/:id/details", Handler: h.Details},
		route.Route{Method: "POST", Path: "/:id/payments", Handler: h.Pay},
		route.Route{Method: "POST", Path: "/:id/ship", Handler: h.Ship},
		route.Route{Method: "POST", Path: "/:id/deliver", Handler: h.Deliver})
	return append(groups, route.Group{Routes: []route.Route{{
		Method: "GET", Path: "/admin/orders",
		Middleware: []fiber.Handler{middleware.RequireUser()}, Handler: h.StaffOrders,
	}}})
}
