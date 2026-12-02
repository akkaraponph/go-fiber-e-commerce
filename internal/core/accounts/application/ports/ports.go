package ports

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/refactorroom/go-fiber-e-commerce/internal/core/commerce"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/accounts/domain"
)

type Registration struct {
	FirstName   string `json:"first_name"`
	LastName    string `json:"last_name"`
	Email       string `json:"email"`
	Username    string `json:"username"`
	Password    string `json:"password"`
	Address     string `json:"address"`
	PhoneNumber string `json:"phone_number"`
}

type Repository interface {
	Insert(context.Context, domain.Account) (domain.Account, error)
	FindEmail(context.Context, string) (domain.Account, error)
	Find(context.Context, uuid.UUID) (domain.Account, error)
	SetLastLogin(context.Context, uuid.UUID) error
	Actor(context.Context, uuid.UUID) (commerce.Actor, error)
	Profile(context.Context, uuid.UUID) (domain.Profile, error)
	SaveProfile(context.Context, domain.Profile) (domain.Profile, error)
	Roles(context.Context) ([]domain.Role, error)
	AssignRole(context.Context, uuid.UUID, string) error
	SetVerified(context.Context, uuid.UUID) error
	SetTwoFactor(context.Context, uuid.UUID, bool) error
	SaveSession(context.Context, domain.Session) error
	AccessOwner(context.Context, string) (uuid.UUID, error)
	UseRefresh(context.Context, string) (uuid.UUID, error)
	Revoke(context.Context, uuid.UUID, string) error
	LockAccount(context.Context, uuid.UUID) error
	LastChallenge(context.Context, uuid.UUID, string) (time.Time, error)
	SaveChallenge(context.Context, domain.Challenge) error
	TryChallenge(context.Context, uuid.UUID, *uuid.UUID, string, string) (uuid.UUID, bool, error)
	Enqueue(context.Context, domain.Email) error
	NextEmail(context.Context) (domain.Email, error)
	FinishEmail(context.Context, uuid.UUID, string) error
	Emails(context.Context, int, int) ([]domain.Email, error)
}

type Passwords interface {
	Hash(string) (string, error)
	Verify(string, string) (bool, error)
}

type Mailer interface {
	Send(context.Context, domain.Email) error
}

type OAuthGateway interface {
	AuthorizationURL(state, verifier string) string
	Exchange(ctx context.Context, code, verifier string) (domain.OAuthTokens, error)
}

type OAuthRepository interface {
	SaveState(context.Context, string, domain.OAuthState) error
	TakeState(context.Context, string, *uuid.UUID) (domain.OAuthState, error)
	FindLink(context.Context, string) (uuid.UUID, error)
	SaveLink(context.Context, uuid.UUID, domain.OAuthTokens, bool) error
	Unlink(context.Context, uuid.UUID) error
}
