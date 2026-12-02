// Package http is the REST adapter for the accounts module: handler.go serves requests, routes.go maps
// paths, and authenticate.go identifies the caller.
package http

import (
	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/refactorroom/go-fiber-e-commerce/internal/adapters/http/web"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/identity/accounts/domain"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/identity/accounts/port"
)

// Handler serves the accounts endpoints on top of the accounts use cases.
type Handler struct{ svc port.UseCases }

func New(svc port.UseCases) *Handler { return &Handler{svc: svc} }

type credentials struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}
type registrationRequest struct {
	FirstName   string `json:"first_name"`
	LastName    string `json:"last_name"`
	Email       string `json:"email"`
	Username    string `json:"username"`
	Password    string `json:"password"`
	Address     string `json:"address"`
	PhoneNumber string `json:"phone_number"`
}

func (r registrationRequest) command() port.Registration {
	return port.Registration{FirstName: r.FirstName, LastName: r.LastName, Email: r.Email,
		Username: r.Username, Password: r.Password, Address: r.Address, PhoneNumber: r.PhoneNumber}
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

func (h *Handler) Register(c fiber.Ctx) error {
	return web.Input(c, func(in registrationRequest) error {
		out, err := h.svc.Register(c.Context(), in.command())
		return web.Reply(c, 201, out, err)
	})
}

func (h *Handler) Login(c fiber.Ctx) error {
	return web.Input(c, func(in credentials) error {
		out, err := h.svc.Login(c.Context(), in.Email, in.Password)
		return sendGrant(c, out, err)
	})
}

func (h *Handler) Refresh(c fiber.Ctx) error {
	return web.Input(c, func(in refresh) error {
		out, err := h.svc.Refresh(c.Context(), in.Token)
		return sendGrant(c, out, err)
	})
}

func (h *Handler) Logout(c fiber.Ctx) error {
	return web.Input(c, func(in refresh) error {
		if err := h.svc.Logout(c.Context(), web.Actor(c).ID, in.Token); err != nil {
			return web.Error(err)
		}
		return c.SendStatus(204)
	})
}

func (h *Handler) VerifyLogin(c fiber.Ctx) error {
	return web.Input(c, func(in verification) error {
		out, err := h.svc.VerifyLogin(c.Context(), in.ChallengeID, in.Code)
		return sendGrant(c, out, err)
	})
}

func (h *Handler) OAuthStart(c fiber.Ctx) error     { return h.oauthStart(c, false) }
func (h *Handler) OAuthLinkStart(c fiber.Ctx) error { return h.oauthStart(c, true) }

func (h *Handler) OAuthExchange(c fiber.Ctx) error     { return h.oauthExchange(c, false) }
func (h *Handler) OAuthLinkExchange(c fiber.Ctx) error { return h.oauthExchange(c, true) }

func (h *Handler) UnlinkOAuth(c fiber.Ctx) error {
	if err := h.svc.UnlinkOAuth(c.Context(), web.Actor(c).ID); err != nil {
		return web.Error(err)
	}
	return c.SendStatus(204)
}

func (h *Handler) Me(c fiber.Ctx) error {
	out, err := h.svc.Me(c.Context(), web.Actor(c).ID)
	return web.Reply(c, 200, out, err)
}

func (h *Handler) Profile(c fiber.Ctx) error {
	out, err := h.svc.Profile(c.Context(), web.Actor(c).ID)
	return web.Reply(c, 200, out, err)
}

func (h *Handler) SaveProfile(c fiber.Ctx) error {
	return web.Input(c, func(in domain.Profile) error {
		out, err := h.svc.SaveProfile(c.Context(), web.Actor(c).ID, in)
		return web.Reply(c, 200, out, err)
	})
}

func (h *Handler) RequestVerification(c fiber.Ctx) error {
	out, err := h.svc.RequestVerification(c.Context(), web.Actor(c).ID)
	return web.Reply(c, 202, out, err)
}

func (h *Handler) VerifyEmail(c fiber.Ctx) error {
	return web.Input(c, func(in verification) error {
		if err := h.svc.VerifyEmail(c.Context(), web.Actor(c).ID, in.ChallengeID, in.Code); err != nil {
			return web.Error(err)
		}
		return c.SendStatus(204)
	})
}

func (h *Handler) SetTwoFactor(c fiber.Ctx) error {
	return web.Input(c, func(in struct {
		Enabled  bool   `json:"enabled"`
		Password string `json:"password"`
	}) error {
		if err := h.svc.SetTwoFactor(c.Context(), web.Actor(c).ID, in.Password, in.Enabled); err != nil {
			return web.Error(err)
		}
		return c.SendStatus(204)
	})
}

func (h *Handler) Roles(c fiber.Ctx) error {
	out, err := h.svc.Roles(c.Context(), web.Actor(c))
	return web.Reply(c, 200, out, err)
}

func (h *Handler) AssignRole(c fiber.Ctx) error {
	id, err := web.ID(c, "id")
	if err != nil {
		return err
	}
	return web.Input(c, func(in struct {
		RoleID string `json:"role_id"`
	}) error {
		if err := h.svc.AssignRole(c.Context(), web.Actor(c), id, in.RoleID); err != nil {
			return web.Error(err)
		}
		return c.SendStatus(204)
	})
}

func (h *Handler) Emails(c fiber.Ctx) error {
	l, o := web.Page(c)
	out, err := h.svc.Emails(c.Context(), web.Actor(c), l, o)
	return web.Reply(c, 200, out, err)
}

func (h *Handler) oauthStart(c fiber.Ctx, link bool) error {
	var owner *uuid.UUID
	if link {
		id := web.Actor(c).ID
		owner = &id
	}
	out, err := h.svc.StartOAuth(c.Context(), owner)
	c.Set("Cache-Control", "no-store")
	return web.Reply(c, 200, fiber.Map{"authorization_url": out}, err)
}

func (h *Handler) oauthExchange(c fiber.Ctx, link bool) error {
	return web.Input(c, func(in oauthCode) error {
		var owner *uuid.UUID
		if link {
			id := web.Actor(c).ID
			owner = &id
		}
		out, err := h.svc.ExchangeOAuth(c.Context(), owner, in.State, in.Code)
		if link && err == nil {
			return c.SendStatus(204)
		}
		return sendGrant(c, out, err)
	})
}
