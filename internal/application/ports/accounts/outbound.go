package ports

import (
	"context"

	"github.com/google/uuid"
	accountsdomain "github.com/refactorroom/go-fiber-e-commerce/internal/application/domain/accounts"
	"github.com/refactorroom/go-fiber-e-commerce/internal/application/domain/commerce"
)

type Repository interface {
	Insert(context.Context, accountsdomain.Account) (accountsdomain.Account, error)
	FindEmail(context.Context, string) (accountsdomain.Account, error)
	Find(context.Context, uuid.UUID) (accountsdomain.Account, error)
	SetLastLogin(context.Context, uuid.UUID) error
	Actor(context.Context, uuid.UUID) (commerce.Actor, error)
	Profile(context.Context, uuid.UUID) (accountsdomain.Profile, error)
	SaveProfile(context.Context, accountsdomain.Profile) (accountsdomain.Profile, error)
	Roles(context.Context) ([]accountsdomain.Role, error)
	AssignRole(context.Context, uuid.UUID, string) error
	SaveSession(context.Context, accountsdomain.Session) error
	AccessOwner(context.Context, string) (uuid.UUID, error)
	UseRefresh(context.Context, string) (uuid.UUID, error)
	Revoke(context.Context, uuid.UUID, string) error
}

type Passwords interface {
	Hash(string) (string, error)
	Verify(string, string) (bool, error)
}
