package repository

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"

	"github.com/google/uuid"
	"github.com/refactorroom/go-fiber-e-commerce/internal/application/domain/commerce"
	commerceports "github.com/refactorroom/go-fiber-e-commerce/internal/application/ports/commerce"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/identity/accounts/domain"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/identity/accounts/port"
	"github.com/refactorroom/go-fiber-e-commerce/internal/platform/database/postgres"
)

type OAuth struct {
	postgres.Store
	Tx       commerceports.Transactor
	ClientID string
	Key      []byte
}

func (r OAuth) SaveState(ctx context.Context, digest string, s domain.OAuthState) error {
	if err := r.Exec(ctx, `DELETE FROM oauth_states WHERE expires_at<now()`); err != nil {
		return err
	}
	return r.Exec(ctx, `INSERT INTO oauth_states (state_hash,user_id,verifier,expires_at) VALUES (?,?,?,?)`, digest, s.UserID, s.Verifier, s.ExpiresAt)
}
func (r OAuth) TakeState(ctx context.Context, digest string, owner *uuid.UUID) (domain.OAuthState, error) {
	return postgres.One[domain.OAuthState](r.Store, ctx, `DELETE FROM oauth_states
		WHERE state_hash=? AND user_id IS NOT DISTINCT FROM CAST(? AS uuid) AND expires_at>now()
		RETURNING user_id,verifier,expires_at`, digest, owner)
}
func (r OAuth) FindLink(ctx context.Context, subject string) (uuid.UUID, error) {
	type row struct{ UserID uuid.UUID }
	out, err := postgres.One[row](r.Store, ctx, `SELECT t.user_id FROM oauth_access_tokens t JOIN oauth_providers p ON t.provider_id=p.id
		WHERE p.provider_name='google' AND t.provider_subject=? AND t.deleted_at IS NULL`, subject)
	return out.UserID, err
}
func (r OAuth) SaveLink(ctx context.Context, owner uuid.UUID, t domain.OAuthTokens, allowCreate bool) error {
	return r.Tx.WithinTransaction(ctx, func(ctx context.Context) error {
		store := r.Store
		type provider struct{ ID uuid.UUID }
		p, err := postgres.One[provider](store, ctx, `INSERT INTO oauth_providers (provider_name,client_id)
			VALUES ('google',?) ON CONFLICT(provider_name) DO UPDATE SET client_id=excluded.client_id,updated_at=now() RETURNING id`, r.ClientID)
		if err != nil {
			return err
		}
		if !allowCreate {
			_, err := postgres.One[provider](store, ctx, `SELECT id FROM oauth_access_tokens WHERE user_id=? AND provider_id=?
				AND provider_subject=? AND deleted_at IS NULL FOR UPDATE`, owner, p.ID, t.Subject)
			if err != nil {
				return err
			}
		}
		access, err := r.encrypt(t.AccessToken)
		if err != nil {
			return err
		}
		err = store.Change(ctx, `INSERT INTO oauth_access_tokens (user_id,provider_id,provider_subject,access_token,token_type,expires_in)
			VALUES (?,?,?,?,?,?) ON CONFLICT(user_id,provider_id) DO UPDATE SET access_token=excluded.access_token,
			token_type=excluded.token_type,expires_in=excluded.expires_in,updated_at=now(),deleted_at=NULL
			WHERE oauth_access_tokens.provider_subject=excluded.provider_subject`, owner, p.ID, t.Subject, access, t.TokenType, t.ExpiresIn)
		if err == commerce.ErrMissing {
			return commerce.ErrConflict
		}
		if err != nil || t.RefreshToken == "" {
			return err
		}
		refresh, err := r.encrypt(t.RefreshToken)
		if err != nil {
			return err
		}
		return store.Exec(ctx, `INSERT INTO oauth_refresh_tokens (user_id,provider_id,refresh_token) VALUES (?,?,?)
			ON CONFLICT(user_id,provider_id) DO UPDATE SET refresh_token=excluded.refresh_token,updated_at=now(),deleted_at=NULL`, owner, p.ID, refresh)
	})
}

func (r OAuth) Unlink(ctx context.Context, id uuid.UUID) error {
	return r.Tx.WithinTransaction(ctx, func(ctx context.Context) error {
		store := r.Store
		if err := store.Change(ctx, `DELETE FROM oauth_access_tokens t USING oauth_providers p
			WHERE t.provider_id=p.id AND p.provider_name='google' AND t.user_id=?`, id); err != nil {
			return err
		}
		return store.Exec(ctx, `DELETE FROM oauth_refresh_tokens t USING oauth_providers p
			WHERE t.provider_id=p.id AND p.provider_name='google' AND t.user_id=?`, id)
	})
}

func (r OAuth) encrypt(value string) (string, error) {
	block, err := aes.NewCipher(r.Key)
	if err != nil {
		return "", err
	}
	aead, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	nonce := make([]byte, aead.NonceSize())
	rand.Read(nonce)
	return base64.RawStdEncoding.EncodeToString(aead.Seal(nonce, nonce, []byte(value), nil)), nil
}

var _ port.OAuthRepository = OAuth{}
