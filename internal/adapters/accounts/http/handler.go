// Package http is the REST adapter for the accounts module: handler.go serves requests, routes.go maps
// paths, and authenticate.go identifies the caller.
package http

import (
	"github.com/gofiber/fiber/v3"
	accountsdomain "github.com/refactorroom/go-fiber-e-commerce/internal/application/domain/accounts"
	accountsports "github.com/refactorroom/go-fiber-e-commerce/internal/application/ports/accounts"
	"github.com/refactorroom/go-fiber-e-commerce/internal/shared/helpers"
)

// Handler serves the accounts endpoints on top of the accounts use cases.
type Handler struct{ svc accountsports.UseCases }

func New(svc accountsports.UseCases) *Handler { return &Handler{svc: svc} }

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

func (r registrationRequest) command() accountsports.Registration {
	return accountsports.Registration{FirstName: r.FirstName, LastName: r.LastName, Email: r.Email,
		Username: r.Username, Password: r.Password, Address: r.Address, PhoneNumber: r.PhoneNumber}
}

type refresh struct {
	Token string `json:"refresh_token"`
}

func sendGrant(c fiber.Ctx, g accountsdomain.Grant, err error) error {
	c.Set("Cache-Control", "no-store")
	return helpers.Reply(c, 200, g, err)
}

func (h *Handler) Register(c fiber.Ctx) error {
	return helpers.Input(c, func(in registrationRequest) error {
		out, err := h.svc.Register(c.Context(), in.command())
		return helpers.Reply(c, 201, out, err)
	})
}

func (h *Handler) Login(c fiber.Ctx) error {
	return helpers.Input(c, func(in credentials) error {
		out, err := h.svc.Login(c.Context(), in.Email, in.Password)
		return sendGrant(c, out, err)
	})
}

func (h *Handler) Refresh(c fiber.Ctx) error {
	return helpers.Input(c, func(in refresh) error {
		out, err := h.svc.Refresh(c.Context(), in.Token)
		return sendGrant(c, out, err)
	})
}

func (h *Handler) Logout(c fiber.Ctx) error {
	return helpers.Input(c, func(in refresh) error {
		if err := h.svc.Logout(c.Context(), helpers.Actor(c).ID, in.Token); err != nil {
			return helpers.Error(err)
		}
		return c.SendStatus(204)
	})
}

func (h *Handler) Me(c fiber.Ctx) error {
	out, err := h.svc.Me(c.Context(), helpers.Actor(c).ID)
	return helpers.Reply(c, 200, out, err)
}

func (h *Handler) Profile(c fiber.Ctx) error {
	out, err := h.svc.Profile(c.Context(), helpers.Actor(c).ID)
	return helpers.Reply(c, 200, out, err)
}

func (h *Handler) SaveProfile(c fiber.Ctx) error {
	return helpers.Input(c, func(in accountsdomain.Profile) error {
		out, err := h.svc.SaveProfile(c.Context(), helpers.Actor(c).ID, in)
		return helpers.Reply(c, 200, out, err)
	})
}

func (h *Handler) Roles(c fiber.Ctx) error {
	out, err := h.svc.Roles(c.Context(), helpers.Actor(c))
	return helpers.Reply(c, 200, out, err)
}

func (h *Handler) AssignRole(c fiber.Ctx) error {
	id, err := helpers.ID(c, "id")
	if err != nil {
		return err
	}
	return helpers.Input(c, func(in struct {
		RoleID string `json:"role_id"`
	}) error {
		if err := h.svc.AssignRole(c.Context(), helpers.Actor(c), id, in.RoleID); err != nil {
			return helpers.Error(err)
		}
		return c.SendStatus(204)
	})
}
