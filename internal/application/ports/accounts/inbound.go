package ports

import (
	"context"

	"github.com/google/uuid"
	accountsdomain "github.com/refactorroom/go-fiber-e-commerce/internal/application/domain/accounts"
	"github.com/refactorroom/go-fiber-e-commerce/internal/application/domain/commerce"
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
	Register(context.Context, Registration) (accountsdomain.Account, error)
	BootstrapAdmin(context.Context, Registration) error
	Login(context.Context, string, string) (accountsdomain.Grant, error)
	Authenticate(context.Context, string) (commerce.Actor, error)
	Refresh(context.Context, string) (accountsdomain.Grant, error)
	Logout(context.Context, uuid.UUID, string) error
	Me(context.Context, uuid.UUID) (accountsdomain.Account, error)
	Profile(context.Context, uuid.UUID) (accountsdomain.Profile, error)
	SaveProfile(context.Context, uuid.UUID, accountsdomain.Profile) (accountsdomain.Profile, error)
	Roles(context.Context, commerce.Actor) ([]accountsdomain.Role, error)
	AssignRole(context.Context, commerce.Actor, uuid.UUID, string) error
}
