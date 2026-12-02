package application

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

	"github.com/google/uuid"
	"github.com/refactorroom/go-fiber-e-commerce/internal/application/domain/commerce"
	commerceports "github.com/refactorroom/go-fiber-e-commerce/internal/application/ports/commerce"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/identity/accounts/domain"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/identity/accounts/port"
)

const accessLifetime = 15 * time.Minute
const refreshLifetime = 30 * 24 * time.Hour

var usernamePattern = regexp.MustCompile(`^[a-zA-Z0-9_]{3,50}$`)

type Accounts struct {
	repo      port.Repository
	passwords port.Passwords
	tx        commerceports.Transactor
	audit     commerceports.Auditor
	oauth     port.OAuthGateway
	oauthRepo port.OAuthRepository
}

func NewAccountService(r port.Repository, p port.Passwords, t commerceports.Transactor, a commerceports.Auditor, o port.OAuthGateway, or port.OAuthRepository) *Accounts {
	return &Accounts{repo: r, passwords: p, tx: t, audit: a, oauth: o, oauthRepo: or}
}

func normalizeEmail(s string) (string, error) {
	s = strings.ToLower(strings.TrimSpace(s))
	e, err := mail.ParseAddress(s)
	if err != nil || e.Address != s || len(s) > 254 {
		return "", commerce.ErrInvalid
	}
	return s, nil
}

func (s *Accounts) Register(ctx context.Context, in port.Registration) (domain.Account, error) {
	return s.createAccount(ctx, in, "customer")
}

func (s *Accounts) BootstrapAdmin(ctx context.Context, in port.Registration) error {
	_, err := s.createAccount(ctx, in, "admin")
	if errors.Is(err, commerce.ErrConflict) {
		account, lookupErr := s.repo.FindEmail(ctx, strings.ToLower(strings.TrimSpace(in.Email)))
		if lookupErr == nil && account.RoleID == "admin" && account.Status == "active" {
			return nil
		}
	}
	return err
}

func (s *Accounts) createAccount(ctx context.Context, in port.Registration, role string) (domain.Account, error) {
	email, err := normalizeEmail(in.Email)
	a := domain.Account{FirstName: strings.TrimSpace(in.FirstName), LastName: strings.TrimSpace(in.LastName),
		Username: strings.ToLower(strings.TrimSpace(in.Username)), Email: email, Address: strings.TrimSpace(in.Address),
		PhoneNumber: strings.TrimSpace(in.PhoneNumber), RoleID: role, Status: "active"}
	if err != nil || !usernamePattern.MatchString(a.Username) || len(in.Password) < 12 || len(in.Password) > 128 ||
		len(a.FirstName) > 100 || len(a.LastName) > 100 || len(a.Address) > 255 || len(a.PhoneNumber) > 50 {
		return domain.Account{}, commerce.ErrInvalid
	}
	a.Password, err = s.passwords.Hash(in.Password)
	if err != nil {
		return domain.Account{}, err
	}
	a, err = s.repo.Insert(ctx, a)
	a.Password = ""
	return a, err
}

func token() (string, error) {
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

func validToken(value string) bool {
	if len(value) != 43 {
		return false
	}
	_, err := base64.RawURLEncoding.DecodeString(value)
	return err == nil
}

func (s *Accounts) issue(ctx context.Context, id uuid.UUID, now time.Time) (domain.Grant, error) {
	access, err := token()
	if err != nil {
		return domain.Grant{}, err
	}
	refresh, err := token()
	if err != nil {
		return domain.Grant{}, err
	}
	out := domain.Grant{AccessToken: access, RefreshToken: refresh, ExpiresIn: int(accessLifetime / time.Second)}
	err = s.repo.SaveSession(ctx, domain.Session{UserID: id, Token: digest(out.RefreshToken), AccessToken: digest(out.AccessToken),
		ExpiresAt: now.Add(refreshLifetime), AccessExpiresAt: now.Add(accessLifetime)})
	if err != nil {
		return domain.Grant{}, err
	}
	return out, nil
}

func (s *Accounts) Login(ctx context.Context, email, password string) (domain.Grant, error) {
	email, err := normalizeEmail(email)
	if err != nil || len(password) > 128 {
		return domain.Grant{}, commerce.ErrUnauthorized
	}
	a, err := s.repo.FindEmail(ctx, email)
	if err != nil && !errors.Is(err, commerce.ErrMissing) {
		return domain.Grant{}, err
	}
	match, verifyErr := s.passwords.Verify(password, a.Password)
	if verifyErr != nil {
		return domain.Grant{}, verifyErr
	}
	if !match || a.Status != "active" {
		return domain.Grant{}, commerce.ErrUnauthorized
	}
	return s.beginLogin(ctx, a)
}

func (s *Accounts) beginLogin(ctx context.Context, a domain.Account) (domain.Grant, error) {
	if a.Status != "active" {
		return domain.Grant{}, commerce.ErrUnauthorized
	}
	if a.TwoFactorEnabled {
		ch, err := s.requestCode(ctx, a.ID, "login")
		if err != nil {
			return domain.Grant{}, err
		}
		return domain.Grant{ChallengeID: &ch.ID}, nil
	}
	return s.finishLogin(ctx, a.ID)
}

func (s *Accounts) finishLogin(ctx context.Context, id uuid.UUID) (out domain.Grant, err error) {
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
	if !validToken(access) {
		return commerce.Actor{}, commerce.ErrUnauthorized
	}
	owner, err := s.repo.AccessOwner(ctx, digest(access))
	if errors.Is(err, commerce.ErrMissing) {
		return commerce.Actor{}, commerce.ErrUnauthorized
	}
	if err != nil {
		return commerce.Actor{}, err
	}
	return s.Actor(ctx, owner)
}

func (s *Accounts) Actor(ctx context.Context, id uuid.UUID) (commerce.Actor, error) {
	a, err := s.repo.Actor(ctx, id)
	if errors.Is(err, commerce.ErrMissing) {
		return a, commerce.ErrUnauthorized
	}
	return a, err
}

func (s *Accounts) Refresh(ctx context.Context, value string) (out domain.Grant, err error) {
	if !validToken(value) {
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
	if !validToken(value) {
		return commerce.ErrInvalid
	}
	return s.repo.Revoke(ctx, id, digest(value))
}

func (s *Accounts) Me(ctx context.Context, id uuid.UUID) (domain.Account, error) {
	a, err := s.repo.Find(ctx, id)
	a.Password = ""
	return a, err
}

func (s *Accounts) Profile(ctx context.Context, id uuid.UUID) (domain.Profile, error) {
	return s.repo.Profile(ctx, id)
}

func (s *Accounts) SaveProfile(ctx context.Context, id uuid.UUID, p domain.Profile) (domain.Profile, error) {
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

func (s *Accounts) Roles(ctx context.Context, a commerce.Actor) ([]domain.Role, error) {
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

func (s *Accounts) Emails(ctx context.Context, a commerce.Actor, limit, offset int) ([]domain.Email, error) {
	if err := a.Require(commerce.ManageAccounts); err != nil {
		return nil, err
	}
	return s.repo.Emails(ctx, limit, offset)
}

var _ port.UseCases = (*Accounts)(nil)
