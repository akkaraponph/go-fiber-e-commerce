package http

import (
	"github.com/gofiber/fiber/v3"
	"github.com/refactorroom/go-fiber-e-commerce/internal/adapters/http/middleware"
	"github.com/refactorroom/go-fiber-e-commerce/internal/adapters/http/route"
)

// Routes lists the coupon endpoints; the whole /admin/coupons group requires authentication.
func (h *Handler) Routes() []route.Group {
	return []route.Group{{
		Prefix: "/admin/coupons", Middleware: []fiber.Handler{middleware.RequireUser()},
		Routes: []route.Route{
			{Method: "POST", Path: "/", Handler: h.CreateCoupon},
			{Method: "GET", Path: "/", Handler: h.ListCoupons},
			{Method: "DELETE", Path: "/:id", Handler: h.ArchiveCoupon},
		},
	}}
}
