package http

import (
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/limiter"
	"github.com/refactorroom/go-fiber-e-commerce/internal/adapters/http/middleware"
	"github.com/refactorroom/go-fiber-e-commerce/internal/adapters/http/route"
)

// Routes lists the accounts endpoints in registration order: the rate-limited /auth group (OAuth routes
// included), then the authenticated /me and /admin groups. Authenticate is mounted by the module router.
func (h *Handler) Routes() []route.Group {
	auth := func() []fiber.Handler { return []fiber.Handler{middleware.RequireUser()} }
	return []route.Group{
		{Prefix: "/auth", Middleware: []fiber.Handler{limiter.New(limiter.Config{Max: 30, Expiration: time.Minute,
			LimitReached: func(c fiber.Ctx) error { return fiber.NewError(429, "too many authentication requests") }})}, Routes: []route.Route{
			{Method: "POST", Path: "/register", Handler: h.Register},
			{Method: "POST", Path: "/login", Handler: h.Login},
			{Method: "POST", Path: "/refresh", Handler: h.Refresh},
			{Method: "POST", Path: "/logout", Middleware: auth(), Handler: h.Logout},
			{Method: "POST", Path: "/login/verify", Handler: h.VerifyLogin},
			{Method: "POST", Path: "/oauth/google/start", Handler: h.OAuthStart},
			{Method: "POST", Path: "/oauth/google/exchange", Handler: h.OAuthExchange},
			{Method: "POST", Path: "/oauth/google/link/start", Middleware: auth(), Handler: h.OAuthLinkStart},
			{Method: "POST", Path: "/oauth/google/link/exchange", Middleware: auth(), Handler: h.OAuthLinkExchange},
			{Method: "DELETE", Path: "/oauth/google/link", Middleware: auth(), Handler: h.UnlinkOAuth},
		}},
		{Prefix: "/me", Middleware: auth(), Routes: []route.Route{
			{Method: "GET", Path: "/", Handler: h.Me},
			{Method: "GET", Path: "/profile", Handler: h.Profile},
			{Method: "PUT", Path: "/profile", Handler: h.SaveProfile},
			{Method: "POST", Path: "/email/verification", Handler: h.RequestVerification},
			{Method: "POST", Path: "/email/verify", Handler: h.VerifyEmail},
			{Method: "PUT", Path: "/two-factor", Handler: h.SetTwoFactor},
		}},
		{Prefix: "/admin", Middleware: auth(), Routes: []route.Route{
			{Method: "GET", Path: "/roles", Handler: h.Roles},
			{Method: "PUT", Path: "/users/:id/role", Handler: h.AssignRole},
			{Method: "GET", Path: "/emails", Handler: h.Emails},
		}},
	}
}
