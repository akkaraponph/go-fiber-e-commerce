package application

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/refactorroom/go-fiber-e-commerce/internal/application/domain/commerce"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/identity/accounts/domain"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/identity/accounts/port"
)

type accountRepoStub struct {
	port.Repository
	inserted  domain.Account
	account   domain.Account
	session   domain.Session
	insertErr error
}

func (r *accountRepoStub) Insert(_ context.Context, account domain.Account) (domain.Account, error) {
	r.inserted = account
	account.ID = uuid.New()
	return account, r.insertErr
}

func (r *accountRepoStub) FindEmail(context.Context, string) (domain.Account, error) {
	return r.account, nil
}

func (r *accountRepoStub) SaveSession(_ context.Context, session domain.Session) error {
	r.session = session
	return nil
}

func (r *accountRepoStub) SetLastLogin(context.Context, uuid.UUID) error { return nil }

type passwordStub struct{}

func (passwordStub) Hash(value string) (string, error) { return "hashed:" + value, nil }
func (passwordStub) Verify(value, hash string) (bool, error) {
	return hash == "hashed:"+value, nil
}

type transactionStub struct{}

func (transactionStub) WithinTransaction(ctx context.Context, fn func(context.Context) error) error {
	return fn(ctx)
}

func TestRegisterNormalizesAndHashesCredentials(t *testing.T) {
	repo := &accountRepoStub{}
	svc := NewAccountService(repo, passwordStub{}, transactionStub{}, nil, nil, nil)

	account, err := svc.Register(context.Background(), port.Registration{
		FirstName: " Ada ", LastName: " Lovelace ", Email: " ADA@Example.COM ",
		Username: "Ada_L", Password: "a sufficiently long password",
	})
	if err != nil {
		t.Fatalf("Register() error = %v", err)
	}
	if repo.inserted.Email != "ada@example.com" || repo.inserted.Username != "ada_l" ||
		repo.inserted.FirstName != "Ada" || repo.inserted.Password != "hashed:a sufficiently long password" {
		t.Fatalf("unexpected account sent to repository: %+v", repo.inserted)
	}
	if account.Password != "" {
		t.Fatal("Register() returned a password hash")
	}
}

func TestRegisterRejectsInvalidInputBeforePersistence(t *testing.T) {
	repo := &accountRepoStub{}
	svc := NewAccountService(repo, passwordStub{}, transactionStub{}, nil, nil, nil)
	_, err := svc.Register(context.Background(), port.Registration{Email: "not-an-email", Username: "x", Password: "short"})
	if !errors.Is(err, commerce.ErrInvalid) {
		t.Fatalf("Register() error = %v, want ErrInvalid", err)
	}
	if repo.inserted.ID != uuid.Nil || repo.inserted.Email != "" {
		t.Fatal("invalid registration reached repository")
	}
}

func TestLoginReturnsUnauthorizedForWrongPassword(t *testing.T) {
	repo := &accountRepoStub{account: domain.Account{
		ID: uuid.New(), Email: "person@example.com", Password: "hashed:correct horse battery staple", Status: "active",
	}}
	svc := NewAccountService(repo, passwordStub{}, transactionStub{}, nil, nil, nil)
	_, err := svc.Login(context.Background(), "person@example.com", "incorrect password")
	if !errors.Is(err, commerce.ErrUnauthorized) {
		t.Fatalf("Login() error = %v, want ErrUnauthorized", err)
	}
}

func TestRegisterPropagatesRepositoryError(t *testing.T) {
	repo := &accountRepoStub{insertErr: commerce.ErrConflict}
	svc := NewAccountService(repo, passwordStub{}, transactionStub{}, nil, nil, nil)
	_, err := svc.Register(context.Background(), port.Registration{
		FirstName: "Ada", Email: "ada@example.com", Username: "ada_l", Password: "a sufficiently long password",
	})
	if !errors.Is(err, commerce.ErrConflict) {
		t.Fatalf("Register() error = %v, want ErrConflict", err)
	}
}

func TestLoginStoresOnlyTokenDigests(t *testing.T) {
	repo := &accountRepoStub{account: domain.Account{
		ID: uuid.New(), Email: "person@example.com", Password: "hashed:correct horse battery staple", Status: "active",
	}}
	svc := NewAccountService(repo, passwordStub{}, transactionStub{}, nil, nil, nil)
	grant, err := svc.Login(context.Background(), "person@example.com", "correct horse battery staple")
	if err != nil {
		t.Fatalf("Login() error = %v", err)
	}
	if grant.AccessToken == "" || grant.RefreshToken == "" {
		t.Fatalf("grant missing tokens: %+v", grant)
	}
	if repo.session.Token == grant.RefreshToken || repo.session.AccessToken == grant.AccessToken {
		t.Fatal("raw token persisted")
	}
	if repo.session.Token != digest(grant.RefreshToken) || repo.session.AccessToken != digest(grant.AccessToken) {
		t.Fatal("persisted session is not the digest of the issued tokens")
	}
}
