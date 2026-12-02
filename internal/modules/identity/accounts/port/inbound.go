package port

import (
	"context"

	"github.com/google/uuid"
	"github.com/refactorroom/go-fiber-e-commerce/internal/application/domain/commerce"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/identity/accounts/domain"
)

type Registration struct {
	FirstName   string
	LastName    string
	Email       string
	Username    string
	Password    string
	Address     string
	PhoneNumber string
}

// UseCases is the primary port consumed by driving adapters such as HTTP.
type UseCases interface {
	Register(context.Context, Registration) (domain.Account, error)
	BootstrapAdmin(context.Context, Registration) error
	Login(context.Context, string, string) (domain.Grant, error)
	Authenticate(context.Context, string) (commerce.Actor, error)
	Actor(context.Context, uuid.UUID) (commerce.Actor, error)
	Refresh(context.Context, string) (domain.Grant, error)
	Logout(context.Context, uuid.UUID, string) error
	Me(context.Context, uuid.UUID) (domain.Account, error)
	Profile(context.Context, uuid.UUID) (domain.Profile, error)
	SaveProfile(context.Context, uuid.UUID, domain.Profile) (domain.Profile, error)
	Roles(context.Context, commerce.Actor) ([]domain.Role, error)
	AssignRole(context.Context, commerce.Actor, uuid.UUID, string) error
	Emails(context.Context, commerce.Actor, int, int) ([]domain.Email, error)
	RequestVerification(context.Context, uuid.UUID) (domain.Challenge, error)
	VerifyEmail(context.Context, uuid.UUID, uuid.UUID, string) error
	VerifyLogin(context.Context, uuid.UUID, string) (domain.Grant, error)
	SetTwoFactor(context.Context, uuid.UUID, string, bool) error
	StartOAuth(context.Context, *uuid.UUID) (string, error)
	ExchangeOAuth(context.Context, *uuid.UUID, string, string) (domain.Grant, error)
	UnlinkOAuth(context.Context, uuid.UUID) error
	DeliverOne(context.Context, Mailer) (bool, error)
}
