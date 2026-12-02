package http

import (
	"strings"

	"github.com/gofiber/fiber/v3"
	"github.com/refactorroom/go-fiber-e-commerce/internal/adapters/http/middleware"
	"github.com/refactorroom/go-fiber-e-commerce/internal/application/domain/commerce"
	accountsports "github.com/refactorroom/go-fiber-e-commerce/internal/application/ports/accounts"
	"github.com/refactorroom/go-fiber-e-commerce/internal/shared/helpers"
)

// Authenticate identifies bearer-token callers and attaches their actor to the request. It leaves
// anonymous requests for RequireUser to reject.
func Authenticate(s accountsports.UseCases) fiber.Handler {
	return func(c fiber.Ctx) error {
		header := c.Get("Authorization")
		if header != "" {
			scheme, access, ok := strings.Cut(header, " ")
			if !ok || !strings.EqualFold(scheme, "Bearer") || strings.TrimSpace(access) == "" {
				return helpers.Error(commerce.ErrUnauthorized)
			}
			actor, err := s.Authenticate(c.Context(), access)
			if err != nil {
				return helpers.Error(err)
			}
			middleware.SetActor(c, actor)
		}
		return c.Next()
	}
}
