package service

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	accountsdomain "github.com/refactorroom/go-fiber-e-commerce/internal/application/domain/accounts"
	"github.com/refactorroom/go-fiber-e-commerce/internal/application/domain/commerce"
	accountsports "github.com/refactorroom/go-fiber-e-commerce/internal/application/ports/accounts"
)

type accountRepoStub struct {
	accountsports.Repository
	inserted  accountsdomain.Account
	account   accountsdomain.Account
	session   accountsdomain.Session
	owner     uuid.UUID
	insertErr error
}

func (r *accountRepoStub) Insert(_ context.Context, account accountsdomain.Account) (accountsdomain.Account, error) {
	r.inserted = account
	account.ID = uuid.New()
	return account, r.insertErr
}

func (r *accountRepoStub) FindEmail(context.Context, string) (accountsdomain.Account, error) {
	return r.account, nil
}

func (r *accountRepoStub) SaveSession(_ context.Context, session accountsdomain.Session) error {
	r.session = session
	return nil
}

func (r *accountRepoStub) SetLastLogin(context.Context, uuid.UUID) error { return nil }
func (r *accountRepoStub) AccessOwner(context.Context, string) (uuid.UUID, error) {
	return r.owner, nil
}
func (r *accountRepoStub) Actor(_ context.Context, id uuid.UUID) (commerce.Actor, error) {
	return commerce.Actor{ID: id}, nil
}

type passwordStub struct{}

func (passwordStub) Hash(value string) (string, error) { return "hashed:" + value, nil }
func (passwordStub) Verify(value, hash string) (bool, error) {
	return hash == "hashed:"+value, nil
}

type transactionStub struct{}

func (transactionStub) WithinTransaction(ctx context.Context, fn func(context.Context) error) error {
	return fn(ctx)
}

var testJWTKey = []byte("0123456789abcdef0123456789abcdef")

func TestRegisterNormalizesAndHashesCredentials(t *testing.T) {
	repo := &accountRepoStub{}
	svc := NewAccountService(repo, passwordStub{}, transactionStub{}, nil, testJWTKey)

	account, err := svc.Register(context.Background(), accountsports.Registration{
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
	svc := NewAccountService(repo, passwordStub{}, transactionStub{}, nil, testJWTKey)
	_, err := svc.Register(context.Background(), accountsports.Registration{Email: "not-an-email", Username: "x", Password: "short"})
	if !errors.Is(err, commerce.ErrInvalid) {
		t.Fatalf("Register() error = %v, want ErrInvalid", err)
	}
	if repo.inserted.ID != uuid.Nil || repo.inserted.Email != "" {
		t.Fatal("invalid registration reached repository")
	}
}

func TestLoginReturnsUnauthorizedForWrongPassword(t *testing.T) {
	repo := &accountRepoStub{account: accountsdomain.Account{
		ID: uuid.New(), Email: "person@example.com", Password: "hashed:correct horse battery staple", Status: "active",
	}}
	svc := NewAccountService(repo, passwordStub{}, transactionStub{}, nil, testJWTKey)
	_, err := svc.Login(context.Background(), "person@example.com", "incorrect password")
	if !errors.Is(err, commerce.ErrUnauthorized) {
		t.Fatalf("Login() error = %v, want ErrUnauthorized", err)
	}
}

func TestRegisterPropagatesRepositoryError(t *testing.T) {
	repo := &accountRepoStub{insertErr: commerce.ErrConflict}
	svc := NewAccountService(repo, passwordStub{}, transactionStub{}, nil, testJWTKey)
	_, err := svc.Register(context.Background(), accountsports.Registration{
		FirstName: "Ada", Email: "ada@example.com", Username: "ada_l", Password: "a sufficiently long password",
	})
	if !errors.Is(err, commerce.ErrConflict) {
		t.Fatalf("Register() error = %v, want ErrConflict", err)
	}
}

func TestLoginStoresOnlyTokenDigests(t *testing.T) {
	repo := &accountRepoStub{account: accountsdomain.Account{
		ID: uuid.New(), Email: "person@example.com", Password: "hashed:correct horse battery staple", Status: "active",
	}}
	svc := NewAccountService(repo, passwordStub{}, transactionStub{}, nil, testJWTKey)
	grant, err := svc.Login(context.Background(), "person@example.com", "correct horse battery staple")
	if err != nil {
		t.Fatalf("Login() error = %v", err)
	}
	if grant.AccessToken == "" || grant.RefreshToken == "" {
		t.Fatalf("grant missing tokens: %+v", grant)
	}
	if segments := strings.Split(grant.AccessToken, "."); len(segments) != 3 {
		t.Fatalf("access token has %d JWT segments, want 3", len(segments))
	}
	if repo.session.Token == grant.RefreshToken || repo.session.AccessToken == grant.AccessToken {
		t.Fatal("raw token persisted")
	}
	if repo.session.Token != digest(grant.RefreshToken) || repo.session.AccessToken != digest(grant.AccessToken) {
		t.Fatal("persisted session is not the digest of the issued tokens")
	}
	claims := new(jwt.RegisteredClaims)
	parsed, err := jwt.ParseWithClaims(grant.AccessToken, claims, func(*jwt.Token) (any, error) { return testJWTKey, nil },
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}), jwt.WithIssuer(accessTokenIssuer),
		jwt.WithAudience(accessTokenAudience), jwt.WithExpirationRequired())
	if err != nil || !parsed.Valid || claims.Subject != repo.account.ID.String() || claims.ID == "" || claims.ExpiresAt == nil {
		t.Fatalf("issued access token claims invalid: claims=%+v err=%v", claims, err)
	}
}

func TestAuthenticateRequiresSignedUnexpiredJWTAndStoredSession(t *testing.T) {
	userID := uuid.New()
	repo := &accountRepoStub{owner: userID, account: accountsdomain.Account{
		ID: userID, Email: "person@example.com", Password: "hashed:correct horse battery staple", Status: "active",
	}}
	svc := NewAccountService(repo, passwordStub{}, transactionStub{}, nil, testJWTKey)
	grant, err := svc.Login(context.Background(), "person@example.com", "correct horse battery staple")
	if err != nil {
		t.Fatal(err)
	}
	actor, err := svc.Authenticate(context.Background(), grant.AccessToken)
	if err != nil || actor.ID != userID {
		t.Fatalf("Authenticate() = (%+v, %v), want actor %s", actor, err, userID)
	}

	replacement := "x"
	if strings.HasSuffix(grant.AccessToken, replacement) {
		replacement = "y"
	}
	tampered := grant.AccessToken[:len(grant.AccessToken)-1] + replacement
	if _, err := svc.Authenticate(context.Background(), tampered); !errors.Is(err, commerce.ErrUnauthorized) {
		t.Errorf("Authenticate(tampered) error = %v, want unauthorized", err)
	}
	expired, err := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.RegisteredClaims{
		Issuer: accessTokenIssuer, Subject: userID.String(), Audience: jwt.ClaimStrings{accessTokenAudience},
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(-time.Minute)), IssuedAt: jwt.NewNumericDate(time.Now().Add(-2 * time.Minute)),
		NotBefore: jwt.NewNumericDate(time.Now().Add(-2 * time.Minute)), ID: uuid.NewString(),
	}).SignedString(testJWTKey)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Authenticate(context.Background(), expired); !errors.Is(err, commerce.ErrUnauthorized) {
		t.Errorf("Authenticate(expired) error = %v, want unauthorized", err)
	}
	if _, err := svc.Authenticate(context.Background(), grant.RefreshToken); !errors.Is(err, commerce.ErrUnauthorized) {
		t.Errorf("Authenticate(refresh token) error = %v, want unauthorized", err)
	}

	validClaims := func() jwt.RegisteredClaims {
		return jwt.RegisteredClaims{
			Issuer: accessTokenIssuer, Subject: userID.String(), Audience: jwt.ClaimStrings{accessTokenAudience},
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Minute)), IssuedAt: jwt.NewNumericDate(time.Now()),
			NotBefore: jwt.NewNumericDate(time.Now()), ID: uuid.NewString(),
		}
	}
	invalidTokens := []struct {
		name   string
		method jwt.SigningMethod
		claims jwt.RegisteredClaims
	}{
		{name: "wrong algorithm", method: jwt.SigningMethodHS512, claims: validClaims()},
		{name: "missing expiration", method: jwt.SigningMethodHS256, claims: jwt.RegisteredClaims{
			Issuer: accessTokenIssuer, Subject: userID.String(), Audience: jwt.ClaimStrings{accessTokenAudience},
			IssuedAt: jwt.NewNumericDate(time.Now()), NotBefore: jwt.NewNumericDate(time.Now()), ID: uuid.NewString(),
		}},
		{name: "wrong issuer", method: jwt.SigningMethodHS256, claims: func() jwt.RegisteredClaims {
			claims := validClaims()
			claims.Issuer = "another-issuer"
			return claims
		}()},
		{name: "wrong audience", method: jwt.SigningMethodHS256, claims: func() jwt.RegisteredClaims {
			claims := validClaims()
			claims.Audience = jwt.ClaimStrings{"another-audience"}
			return claims
		}()},
	}
	for _, test := range invalidTokens {
		t.Run(test.name, func(t *testing.T) {
			value, err := jwt.NewWithClaims(test.method, test.claims).SignedString(testJWTKey)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := svc.Authenticate(context.Background(), value); !errors.Is(err, commerce.ErrUnauthorized) {
				t.Errorf("Authenticate() error = %v, want unauthorized", err)
			}
		})
	}

	wrongOwner := &accountRepoStub{owner: uuid.New()}
	wrongOwnerSvc := NewAccountService(wrongOwner, passwordStub{}, transactionStub{}, nil, testJWTKey)
	if _, err := wrongOwnerSvc.Authenticate(context.Background(), grant.AccessToken); !errors.Is(err, commerce.ErrUnauthorized) {
		t.Errorf("Authenticate(session owner mismatch) error = %v, want unauthorized", err)
	}
}
