// Package middleware holds shared Fiber middleware.
package middleware

import (
	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/refactorroom/go-fiber-e-commerce/internal/application/domain/commerce"
)

const userIDKey = "user_id"

// UserID returns the authenticated user's id set by an auth middleware. ok is
// false when no identity is present.
func UserID(c fiber.Ctx) (uuid.UUID, bool) {
	id, ok := c.Locals(userIDKey).(uuid.UUID)
	return id, ok && id != uuid.Nil
}

// SetUserID stores the authenticated user's id for the request.
func SetUserID(c fiber.Ctx, id uuid.UUID) { c.Locals(userIDKey, id) }

// RequireUser answers 401 unless an identity is present. Handlers behind it can
// call UserID without re-checking.
func RequireUser() fiber.Handler {
	return func(c fiber.Ctx) error {
		if _, ok := UserID(c); !ok {
			return fiber.NewError(fiber.StatusUnauthorized, "authentication required")
		}
		return c.Next()
	}
}

// DevAuth trusts the X-User-ID header as the caller's identity. It exists only
// so the API can be exercised before real authentication is implemented, and
// must never be enabled where clients are untrusted (see DEV_AUTH). A missing
// or malformed header sets no identity.
func DevAuth() fiber.Handler {
	return func(c fiber.Ctx) error {
		if id, err := uuid.Parse(c.Get("X-User-ID")); err == nil {
			SetUserID(c, id)
		}
		return c.Next()
	}
}

// SetActor attaches the account and its current permissions to the request.
func SetActor(c fiber.Ctx, actor commerce.Actor) {
	SetUserID(c, actor.ID)
	c.Locals("commerce_actor", actor)
}

func CurrentActor(c fiber.Ctx) commerce.Actor {
	actor, ok := c.Locals("commerce_actor").(commerce.Actor)
	if !ok {
		actor.ID, _ = UserID(c)
	}
	return actor
}
