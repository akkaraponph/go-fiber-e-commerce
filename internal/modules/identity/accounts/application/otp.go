package application

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"math/big"
	"time"

	"github.com/google/uuid"
	"github.com/refactorroom/go-fiber-e-commerce/internal/application/domain/commerce"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/identity/accounts/domain"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/identity/accounts/port"
)

func (s *Accounts) RequestVerification(ctx context.Context, id uuid.UUID) (domain.Challenge, error) {
	return s.requestCode(ctx, id, "verify_email")
}

func (s *Accounts) requestCode(ctx context.Context, id uuid.UUID, purpose string) (ch domain.Challenge, err error) {
	err = s.tx.WithinTransaction(ctx, func(ctx context.Context) error {
		if err := s.repo.LockAccount(ctx, id); err != nil {
			return err
		}
		a, err := s.repo.Find(ctx, id)
		if err != nil {
			return err
		}
		if a.Status != "active" {
			return commerce.ErrUnauthorized
		}
		if purpose == "verify_email" && a.EmailVerifiedAt != nil {
			return commerce.ErrConflict
		}
		now := time.Now()
		issued, err := s.repo.LastChallenge(ctx, id, purpose)
		if err != nil && !errors.Is(err, commerce.ErrMissing) {
			return err
		}
		if now.Sub(issued) < time.Minute {
			return commerce.ErrConflict
		}
		n, err := rand.Int(rand.Reader, big.NewInt(1_000_000))
		if err != nil {
			return err
		}
		code := fmt.Sprintf("%06d", n.Int64())
		ch = domain.Challenge{ID: uuid.New(), UserID: id, Purpose: purpose, ExpiresAt: now.Add(10 * time.Minute)}
		ch.Digest = digest(ch.ID.String() + code)
		if err := s.repo.SaveChallenge(ctx, ch); err != nil {
			return err
		}
		return s.repo.Enqueue(ctx, domain.Email{UserID: id, TemporalID: ch.ID, RecipientEmail: a.Email,
			Subject: "Your store verification code", Body: "Your verification code is " + code + ". It expires in 10 minutes."})
	})
	return
}

func (s *Accounts) VerifyEmail(ctx context.Context, id, ch uuid.UUID, code string) error {
	_, err := s.confirm(ctx, &id, ch, code, "verify_email")
	return err
}

func (s *Accounts) VerifyLogin(ctx context.Context, ch uuid.UUID, code string) (domain.Grant, error) {
	return s.confirm(ctx, nil, ch, code, "login")
}

func (s *Accounts) confirm(ctx context.Context, owner *uuid.UUID, ch uuid.UUID, code, purpose string) (out domain.Grant, err error) {
	if ch == uuid.Nil || len(code) != 6 {
		return out, commerce.ErrUnauthorized
	}
	var accepted bool
	err = s.tx.WithinTransaction(ctx, func(ctx context.Context) error {
		id, ok, e := s.repo.TryChallenge(ctx, ch, owner, purpose, digest(ch.String()+code))
		if e != nil || !ok {
			return e
		} // Commit rejected attempts too.
		accepted = true
		if purpose == "verify_email" {
			return s.repo.SetVerified(ctx, id)
		}
		out, e = s.finishLogin(ctx, id)
		return e
	})
	if err == nil && !accepted {
		err = commerce.ErrUnauthorized
	}
	return
}

func (s *Accounts) SetTwoFactor(ctx context.Context, id uuid.UUID, password string, enabled bool) error {
	if len(password) > 128 {
		return commerce.ErrUnauthorized
	}
	a, err := s.repo.Find(ctx, id)
	if err != nil {
		return err
	}
	match, err := s.passwords.Verify(password, a.Password)
	if err != nil {
		return err
	}
	if !match {
		return commerce.ErrUnauthorized
	}
	if enabled && a.EmailVerifiedAt == nil {
		return commerce.ErrConflict
	}
	return s.repo.SetTwoFactor(ctx, id, enabled)
}

// DeliverOne processes one outbox row under a lock; another worker skips it.
func (s *Accounts) DeliverOne(ctx context.Context, m port.Mailer) (bool, error) {
	var processed bool
	err := s.tx.WithinTransaction(ctx, func(ctx context.Context) error {
		email, err := s.repo.NextEmail(ctx)
		if errors.Is(err, commerce.ErrMissing) {
			return nil
		}
		if err != nil {
			return err
		}
		processed = true
		failure := ""
		if err := m.Send(ctx, email); err != nil {
			failure = "SMTP delivery failed"
		}
		return s.repo.FinishEmail(ctx, email.ID, failure)
	})
	return processed, err
}
