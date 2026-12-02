package http

import (
	"errors"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/limiter"
	"github.com/google/uuid"
	"github.com/refactorroom/go-fiber-e-commerce/internal/adapters/http/middleware"
	"github.com/refactorroom/go-fiber-e-commerce/internal/adapters/web"
	"github.com/refactorroom/go-fiber-e-commerce/internal/core/commerce"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/accounts/application/ports"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/accounts/application/service"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/accounts/domain"
)

func Authenticate(s *service.Accounts, dev bool) fiber.Handler {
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

type credentials struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}
type refresh struct {
	Token string `json:"refresh_token"`
}
type verification struct {
	ChallengeID uuid.UUID `json:"challenge_id"`
	Code        string    `json:"code"`
}
type oauthCode struct {
	State string `json:"state"`
	Code  string `json:"code"`
}

func sendGrant(c fiber.Ctx, g domain.Grant, err error) error {
	c.Set("Cache-Control", "no-store")
	if g.ChallengeID != nil {
		return web.Reply(c, 202, g, err)
	}
	return web.Reply(c, 200, g, err)
}

func Register(r fiber.Router, s *service.Accounts) {
	auth := r.Group("/auth", limiter.New(limiter.Config{Max: 30, Expiration: time.Minute,
		LimitReached: func(c fiber.Ctx) error { return fiber.NewError(429, "too many authentication requests") }}))
	auth.Post("/register", func(c fiber.Ctx) error {
		return web.Input(c, func(in ports.Registration) error {
			out, err := s.Register(c.Context(), in)
			return web.Reply(c, 201, out, err)
		})
	})
	auth.Post("/login", func(c fiber.Ctx) error {
		return web.Input(c, func(in credentials) error {
			out, err := s.Login(c.Context(), in.Email, in.Password)
			return sendGrant(c, out, err)
		})
	})
	auth.Post("/refresh", func(c fiber.Ctx) error {
		return web.Input(c, func(in refresh) error {
			out, err := s.Refresh(c.Context(), in.Token)
			return sendGrant(c, out, err)
		})
	})
	auth.Post("/logout", middleware.RequireUser(), func(c fiber.Ctx) error {
		return web.Input(c, func(in refresh) error {
			if err := s.Logout(c.Context(), web.Actor(c).ID, in.Token); err != nil {
				return web.Error(err)
			}
			return c.SendStatus(204)
		})
	})
	auth.Post("/login/verify", func(c fiber.Ctx) error {
		return web.Input(c, func(in verification) error {
			out, err := s.VerifyLogin(c.Context(), in.ChallengeID, in.Code)
			return sendGrant(c, out, err)
		})
	})
	registerOAuth(auth, s)
	me := r.Group("/me", middleware.RequireUser())
	me.Get("/", func(c fiber.Ctx) error {
		out, err := s.Me(c.Context(), web.Actor(c).ID)
		return web.Reply(c, 200, out, err)
	})
	me.Get("/profile", func(c fiber.Ctx) error {
		out, err := s.Profile(c.Context(), web.Actor(c).ID)
		return web.Reply(c, 200, out, err)
	})
	me.Put("/profile", func(c fiber.Ctx) error {
		return web.Input(c, func(in domain.Profile) error {
			out, err := s.SaveProfile(c.Context(), web.Actor(c).ID, in)
			return web.Reply(c, 200, out, err)
		})
	})
	me.Post("/email/verification", func(c fiber.Ctx) error {
		out, err := s.RequestVerification(c.Context(), web.Actor(c).ID)
		return web.Reply(c, 202, out, err)
	})
	me.Post("/email/verify", func(c fiber.Ctx) error {
		return web.Input(c, func(in verification) error {
			if err := s.VerifyEmail(c.Context(), web.Actor(c).ID, in.ChallengeID, in.Code); err != nil {
				return web.Error(err)
			}
			return c.SendStatus(204)
		})
	})
	me.Put("/two-factor", func(c fiber.Ctx) error {
		return web.Input(c, func(in struct {
			Enabled  bool   `json:"enabled"`
			Password string `json:"password"`
		}) error {
			if err := s.SetTwoFactor(c.Context(), web.Actor(c).ID, in.Password, in.Enabled); err != nil {
				return web.Error(err)
			}
			return c.SendStatus(204)
		})
	})
	admin := r.Group("/admin", middleware.RequireUser())
	admin.Get("/roles", func(c fiber.Ctx) error {
		out, err := s.Roles(c.Context(), web.Actor(c))
		return web.Reply(c, 200, out, err)
	})
	admin.Put("/users/:id/role", func(c fiber.Ctx) error {
		id, err := web.ID(c, "id")
		if err != nil {
			return err
		}
		return web.Input(c, func(in struct {
			RoleID string `json:"role_id"`
		}) error {
			if err := s.AssignRole(c.Context(), web.Actor(c), id, in.RoleID); err != nil {
				return web.Error(err)
			}
			return c.SendStatus(204)
		})
	})
	admin.Get("/emails", func(c fiber.Ctx) error {
		l, o := web.Page(c)
		out, err := s.Emails(c.Context(), web.Actor(c), l, o)
		return web.Reply(c, 200, out, err)
	})
}

func registerOAuth(r fiber.Router, s *service.Accounts) {
	g := r.Group("/oauth/google")
	g.Post("/start", oauthStart(s, false))
	g.Post("/exchange", oauthExchange(s, false))
	g.Post("/link/start", middleware.RequireUser(), oauthStart(s, true))
	g.Post("/link/exchange", middleware.RequireUser(), oauthExchange(s, true))
	g.Delete("/link", middleware.RequireUser(), func(c fiber.Ctx) error {
		if err := s.UnlinkOAuth(c.Context(), web.Actor(c).ID); err != nil {
			return web.Error(err)
		}
		return c.SendStatus(204)
	})
}

func oauthStart(s *service.Accounts, link bool) fiber.Handler {
	return func(c fiber.Ctx) error {
		var owner *uuid.UUID
		if link {
			id := web.Actor(c).ID
			owner = &id
		}
		out, err := s.StartOAuth(c.Context(), owner)
		c.Set("Cache-Control", "no-store")
		return web.Reply(c, 200, fiber.Map{"authorization_url": out}, err)
	}
}

func oauthExchange(s *service.Accounts, link bool) fiber.Handler {
	return func(c fiber.Ctx) error {
		return web.Input(c, func(in oauthCode) error {
			var owner *uuid.UUID
			if link {
				id := web.Actor(c).ID
				owner = &id
			}
			out, err := s.ExchangeOAuth(c.Context(), owner, in.State, in.Code)
			if link && err == nil {
				return c.SendStatus(204)
			}
			return sendGrant(c, out, err)
		})
	}
}
