package http

import (
	"errors"
	"strings"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/refactorroom/go-fiber-e-commerce/internal/adapters/http/middleware"
	"github.com/refactorroom/go-fiber-e-commerce/internal/adapters/http/web"
	"github.com/refactorroom/go-fiber-e-commerce/internal/application/domain/commerce"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/identity/accounts/port"
)

// Authenticate identifies the caller from a bearer token (or, in development, X-User-ID) and attaches the
// actor to the request. It never rejects anonymous requests; RequireUser does.
func Authenticate(s port.UseCases, dev bool) fiber.Handler {
	return func(c fiber.Ctx) error {
		header := c.Get("Authorization")
		if header != "" {
			scheme, access, ok := strings.Cut(header, " ")
			if !ok || !strings.EqualFold(scheme, "Bearer") {
				return web.Error(commerce.ErrUnauthorized)
			}
			actor, err := s.Authenticate(c.Context(), access)
			if err != nil {
				return web.Error(err)
			}
			middleware.SetActor(c, actor)
		} else if dev && c.Get("X-User-ID") != "" {
			id, err := uuid.Parse(c.Get("X-User-ID"))
			if err != nil {
				return web.Error(commerce.ErrUnauthorized)
			}
			actor, err := s.Actor(c.Context(), id)
			if err != nil && !errors.Is(err, commerce.ErrUnauthorized) {
				return web.Error(err)
			}
			if err == nil {
				middleware.SetActor(c, actor)
			}
		}
		return c.Next()
	}
}
