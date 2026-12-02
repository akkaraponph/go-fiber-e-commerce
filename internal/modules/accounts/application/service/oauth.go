package service

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/refactorroom/go-fiber-e-commerce/internal/core/commerce"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/accounts/domain"
)

func (s *Accounts) StartOAuth(ctx context.Context, owner *uuid.UUID) (string, error) {
	if s.oauth == nil {
		return "", commerce.ErrUnavailable
	}
	state, verifier := token(), token()
	err := s.oauthRepo.SaveState(ctx, digest(state), domain.OAuthState{
		UserID: owner, Verifier: verifier, ExpiresAt: time.Now().Add(10 * time.Minute),
	})
	if err != nil {
		return "", err
	}
	return s.oauth.AuthorizationURL(state, verifier), nil
}

func (s *Accounts) ExchangeOAuth(ctx context.Context, owner *uuid.UUID, state, code string) (domain.Grant, error) {
	if s.oauth == nil {
		return domain.Grant{}, commerce.ErrUnavailable
	}
	if !validToken(state) || strings.TrimSpace(code) == "" || len(code) > 2048 {
		return domain.Grant{}, commerce.ErrInvalid
	}
	pending, err := s.oauthRepo.TakeState(ctx, digest(state), owner)
	if errors.Is(err, commerce.ErrMissing) {
		return domain.Grant{}, commerce.ErrUnauthorized
	}
	if err != nil {
		return domain.Grant{}, err
	}
	tokens, err := s.oauth.Exchange(ctx, code, pending.Verifier)
	if err != nil {
		return domain.Grant{}, err
	}
	if owner != nil {
		return domain.Grant{}, s.oauthRepo.SaveLink(ctx, *owner, tokens, true)
	}
	id, err := s.oauthRepo.FindLink(ctx, tokens.Subject)
	if errors.Is(err, commerce.ErrMissing) {
		return domain.Grant{}, commerce.ErrUnauthorized
	}
	if err != nil {
		return domain.Grant{}, err
	}
	a, err := s.repo.Find(ctx, id)
	if err != nil {
		return domain.Grant{}, err
	}
	if a.Status != "active" {
		return domain.Grant{}, commerce.ErrUnauthorized
	}
	if err := s.oauthRepo.SaveLink(ctx, id, tokens, false); err != nil {
		if errors.Is(err, commerce.ErrMissing) {
			return domain.Grant{}, commerce.ErrUnauthorized
		}
		return domain.Grant{}, err
	}
	return s.beginLogin(ctx, a)
}

func (s *Accounts) UnlinkOAuth(ctx context.Context, id uuid.UUID) error {
	if s.oauth == nil {
		return commerce.ErrUnavailable
	}
	return s.oauthRepo.Unlink(ctx, id)
}
