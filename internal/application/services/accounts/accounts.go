package service

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/mail"
	"regexp"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	accountsdomain "github.com/refactorroom/go-fiber-e-commerce/internal/application/domain/accounts"
	"github.com/refactorroom/go-fiber-e-commerce/internal/application/domain/commerce"
	accountsports "github.com/refactorroom/go-fiber-e-commerce/internal/application/ports/accounts"
	commerceports "github.com/refactorroom/go-fiber-e-commerce/internal/application/ports/commerce"
)

const accessLifetime = 15 * time.Minute
const refreshLifetime = 30 * 24 * time.Hour

const accessTokenIssuer = "go-fiber-e-commerce"
const accessTokenAudience = "go-fiber-e-commerce-api"

var usernamePattern = regexp.MustCompile(`^[a-zA-Z0-9_]{3,50}$`)

type Accounts struct {
	repo      accountsports.Repository
	passwords accountsports.Passwords
	tx        commerceports.Transactor
	audit     commerceports.Auditor
	jwtKey    []byte
}

func NewAccountService(r accountsports.Repository, p accountsports.Passwords, t commerceports.Transactor, a commerceports.Auditor, jwtKey []byte) *Accounts {
	return &Accounts{repo: r, passwords: p, tx: t, audit: a, jwtKey: append([]byte(nil), jwtKey...)}
}

func normalizeEmail(s string) (string, error) {
	s = strings.ToLower(strings.TrimSpace(s))
	e, err := mail.ParseAddress(s)
	if err != nil || e.Address != s || len(s) > 254 {
		return "", commerce.ErrInvalid
	}
	return s, nil
}

func (s *Accounts) Register(ctx context.Context, in accountsports.Registration) (accountsdomain.Account, error) {
	return s.createAccount(ctx, in, "customer")
}

func (s *Accounts) BootstrapAdmin(ctx context.Context, in accountsports.Registration) error {
	_, err := s.createAccount(ctx, in, "admin")
	if errors.Is(err, commerce.ErrConflict) {
		account, lookupErr := s.repo.FindEmail(ctx, strings.ToLower(strings.TrimSpace(in.Email)))
		if lookupErr == nil && account.RoleID == "admin" && account.Status == "active" {
			return nil
		}
	}
	return err
}

func (s *Accounts) createAccount(ctx context.Context, in accountsports.Registration, role string) (accountsdomain.Account, error) {
	email, err := normalizeEmail(in.Email)
	a := accountsdomain.Account{FirstName: strings.TrimSpace(in.FirstName), LastName: strings.TrimSpace(in.LastName),
		Username: strings.ToLower(strings.TrimSpace(in.Username)), Email: email, Address: strings.TrimSpace(in.Address),
		PhoneNumber: strings.TrimSpace(in.PhoneNumber), RoleID: role, Status: "active"}
	if err != nil || !usernamePattern.MatchString(a.Username) || len(in.Password) < 12 || len(in.Password) > 128 ||
		len(a.FirstName) > 100 || len(a.LastName) > 100 || len(a.Address) > 255 || len(a.PhoneNumber) > 50 {
		return accountsdomain.Account{}, commerce.ErrInvalid
	}
	a.Password, err = s.passwords.Hash(in.Password)
	if err != nil {
		return accountsdomain.Account{}, err
	}
	a, err = s.repo.Insert(ctx, a)
	a.Password = ""
	return a, err
}

func newRefreshToken() (string, error) {
	var value [32]byte
	if _, err := rand.Read(value[:]); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(value[:]), nil
}

func digest(value string) string {
	sum := sha256.Sum256([]byte(value))
	return hex.EncodeToString(sum[:])
}

func validRefreshToken(value string) bool {
	if len(value) != 43 {
		return false
	}
	_, err := base64.RawURLEncoding.DecodeString(value)
	return err == nil
}

func (s *Accounts) issue(ctx context.Context, id uuid.UUID, now time.Time) (accountsdomain.Grant, error) {
	access, err := s.signAccessToken(id, now)
	if err != nil {
		return accountsdomain.Grant{}, err
	}
	refresh, err := newRefreshToken()
	if err != nil {
		return accountsdomain.Grant{}, err
	}
	out := accountsdomain.Grant{AccessToken: access, RefreshToken: refresh, ExpiresIn: int(accessLifetime / time.Second)}
	err = s.repo.SaveSession(ctx, accountsdomain.Session{UserID: id, Token: digest(out.RefreshToken), AccessToken: digest(out.AccessToken),
		ExpiresAt: now.Add(refreshLifetime), AccessExpiresAt: now.Add(accessLifetime)})
	if err != nil {
		return accountsdomain.Grant{}, err
	}
	return out, nil
}

func (s *Accounts) signAccessToken(id uuid.UUID, now time.Time) (string, error) {
	claims := jwt.RegisteredClaims{
		Issuer:    accessTokenIssuer,
		Subject:   id.String(),
		Audience:  jwt.ClaimStrings{accessTokenAudience},
		ExpiresAt: jwt.NewNumericDate(now.Add(accessLifetime)),
		IssuedAt:  jwt.NewNumericDate(now),
		NotBefore: jwt.NewNumericDate(now),
		ID:        uuid.NewString(),
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(s.jwtKey)
}

func (s *Accounts) accessTokenSubject(value string) (uuid.UUID, error) {
	claims := new(jwt.RegisteredClaims)
	parsed, err := jwt.ParseWithClaims(value, claims, func(token *jwt.Token) (any, error) {
		if token.Method != jwt.SigningMethodHS256 {
			return nil, commerce.ErrUnauthorized
		}
		return s.jwtKey, nil
	}, jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithIssuer(accessTokenIssuer), jwt.WithAudience(accessTokenAudience),
		jwt.WithExpirationRequired(), jwt.WithIssuedAt(), jwt.WithNotBeforeRequired())
	if err != nil || parsed == nil || !parsed.Valid || claims.ID == "" {
		return uuid.Nil, commerce.ErrUnauthorized
	}
	id, err := uuid.Parse(claims.Subject)
	if err != nil || id == uuid.Nil {
		return uuid.Nil, commerce.ErrUnauthorized
	}
	return id, nil
}

func (s *Accounts) Login(ctx context.Context, email, password string) (accountsdomain.Grant, error) {
	email, err := normalizeEmail(email)
	if err != nil || len(password) > 128 {
		return accountsdomain.Grant{}, commerce.ErrUnauthorized
	}
	a, err := s.repo.FindEmail(ctx, email)
	if err != nil && !errors.Is(err, commerce.ErrMissing) {
		return accountsdomain.Grant{}, err
	}
	match, verifyErr := s.passwords.Verify(password, a.Password)
	if verifyErr != nil {
		return accountsdomain.Grant{}, verifyErr
	}
	if !match || a.Status != "active" {
		return accountsdomain.Grant{}, commerce.ErrUnauthorized
	}
	return s.beginLogin(ctx, a)
}

func (s *Accounts) beginLogin(ctx context.Context, a accountsdomain.Account) (accountsdomain.Grant, error) {
	if a.Status != "active" {
		return accountsdomain.Grant{}, commerce.ErrUnauthorized
	}
	return s.finishLogin(ctx, a.ID)
}

func (s *Accounts) finishLogin(ctx context.Context, id uuid.UUID) (out accountsdomain.Grant, err error) {
	err = s.tx.WithinTransaction(ctx, func(ctx context.Context) error {
		if err := s.repo.SetLastLogin(ctx, id); err != nil {
			return err
		}
		out, err = s.issue(ctx, id, time.Now())
		return err
	})
	return
}

func (s *Accounts) Authenticate(ctx context.Context, access string) (commerce.Actor, error) {
	claimOwner, err := s.accessTokenSubject(access)
	if err != nil {
		return commerce.Actor{}, err
	}
	owner, err := s.repo.AccessOwner(ctx, digest(access))
	if errors.Is(err, commerce.ErrMissing) {
		return commerce.Actor{}, commerce.ErrUnauthorized
	}
	if err != nil {
		return commerce.Actor{}, err
	}
	if owner != claimOwner {
		return commerce.Actor{}, commerce.ErrUnauthorized
	}
	return s.actor(ctx, owner)
}

func (s *Accounts) actor(ctx context.Context, id uuid.UUID) (commerce.Actor, error) {
	a, err := s.repo.Actor(ctx, id)
	if errors.Is(err, commerce.ErrMissing) {
		return a, commerce.ErrUnauthorized
	}
	return a, err
}

func (s *Accounts) Refresh(ctx context.Context, value string) (out accountsdomain.Grant, err error) {
	if !validRefreshToken(value) {
		return out, commerce.ErrUnauthorized
	}
	err = s.tx.WithinTransaction(ctx, func(ctx context.Context) error {
		id, e := s.repo.UseRefresh(ctx, digest(value))
		if errors.Is(e, commerce.ErrMissing) {
			return commerce.ErrUnauthorized
		}
		if e != nil {
			return e
		}
		out, e = s.issue(ctx, id, time.Now())
		return e
	})
	return
}

func (s *Accounts) Logout(ctx context.Context, id uuid.UUID, value string) error {
	if !validRefreshToken(value) {
		return commerce.ErrInvalid
	}
	return s.repo.Revoke(ctx, id, digest(value))
}

func (s *Accounts) Me(ctx context.Context, id uuid.UUID) (accountsdomain.Account, error) {
	a, err := s.repo.Find(ctx, id)
	a.Password = ""
	return a, err
}

func (s *Accounts) Profile(ctx context.Context, id uuid.UUID) (accountsdomain.Profile, error) {
	return s.repo.Profile(ctx, id)
}

func (s *Accounts) SaveProfile(ctx context.Context, id uuid.UUID, p accountsdomain.Profile) (accountsdomain.Profile, error) {
	p.UserID = id
	if len(p.ProfilePicture) > 255 {
		return p, commerce.ErrInvalid
	}
	if p.DateOfBirth != nil {
		d, err := time.Parse(time.DateOnly, *p.DateOfBirth)
		if err != nil || d.After(time.Now()) || d.Year() < 1900 {
			return p, commerce.ErrInvalid
		}
	}
	for _, field := range []*json.RawMessage{&p.Preferences, &p.SocialMediaLinks} {
		if len(*field) == 0 {
			*field = json.RawMessage("{}")
		}
		var object map[string]json.RawMessage
		if len(*field) > 8000 || json.Unmarshal(*field, &object) != nil || object == nil {
			return p, commerce.ErrInvalid
		}
	}
	return s.repo.SaveProfile(ctx, p)
}

func (s *Accounts) Roles(ctx context.Context, a commerce.Actor) ([]accountsdomain.Role, error) {
	if err := a.Require(commerce.ManageAccounts); err != nil {
		return nil, err
	}
	return s.repo.Roles(ctx)
}

func (s *Accounts) AssignRole(ctx context.Context, a commerce.Actor, id uuid.UUID, role string) error {
	if err := a.Require(commerce.ManageAccounts); err != nil {
		return err
	}
	if id == a.ID {
		return commerce.ErrConflict
	}
	if role != "admin" && role != "seller" && role != "customer" {
		return commerce.ErrInvalid
	}
	return s.tx.WithinTransaction(ctx, func(ctx context.Context) error {
		if err := s.repo.AssignRole(ctx, id, role); err != nil {
			return err
		}
		return s.audit.Record(ctx, commerce.AuditEvent{EntityType: "user", EntityID: id, Action: "assign_role", UserID: a.ID, Description: role})
	})
}

var _ accountsports.UseCases = (*Accounts)(nil)
