package http

import (
	"github.com/gofiber/fiber/v3"
	"github.com/refactorroom/go-fiber-e-commerce/internal/adapters/http/middleware"
	"github.com/refactorroom/go-fiber-e-commerce/internal/adapters/http/route"
)

// Routes lists the cart endpoints under /carts, all behind group-level authentication. The static
// /active route is listed before /:id, and the editor routes appear only for an editable handler.
func (h *Handler) Routes() []route.Group {
	routes := []route.Route{{Method: "POST", Path: "/", Handler: h.Create}}
	if h.editor != nil {
		routes = append(routes,
			route.Route{Method: "GET", Path: "/active", Handler: h.Active},
			route.Route{Method: "PUT", Path: "/:id/items/:item", Handler: h.SetQuantity},
			route.Route{Method: "DELETE", Path: "/:id/items/:item", Handler: h.RemoveItem})
	}
	routes = append(routes,
		route.Route{Method: "GET", Path: "/:id", Handler: h.Get},
		route.Route{Method: "POST", Path: "/:id/items", Handler: h.AddItem})
	return []route.Group{{Prefix: "/carts", Middleware: []fiber.Handler{middleware.RequireUser()}, Routes: routes}}
}
