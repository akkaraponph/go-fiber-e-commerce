package commerce

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
)

var (
	ErrInvalid      = errors.New("invalid input")
	ErrMissing      = errors.New("resource not found")
	ErrConflict     = errors.New("resource conflicts with its current state")
	ErrDenied       = errors.New("permission denied")
	ErrUnauthorized = errors.New("invalid or expired credentials")
	ErrUnavailable  = errors.New("integration unavailable")
)

const (
	ManageCatalog  = "catalog:write"
	ManageOrders   = "orders:fulfill"
	ManageCoupons  = "coupons:write"
	ManageReviews  = "reviews:moderate"
	ManageAccounts = "accounts:write"
	ReadAudit      = "audit:read"
)

type Actor struct {
	ID          uuid.UUID
	Permissions map[string]bool
}

func (a Actor) Require(permission string) error {
	if a.ID == uuid.Nil {
		return ErrUnauthorized
	}
	if !a.Permissions[permission] {
		return ErrDenied
	}
	return nil
}

type Transactor interface {
	WithinTransaction(context.Context, func(context.Context) error) error
}

type AuditEvent struct {
	ID          uuid.UUID `json:"id"`
	EntityType  string    `json:"entity_type"`
	EntityID    uuid.UUID `json:"entity_id"`
	Action      string    `json:"action"`
	UserID      uuid.UUID `json:"user_id"`
	Description string    `json:"description"`
}

type Auditor interface {
	Record(context.Context, AuditEvent) error
}

type AuditEntry struct {
	AuditEvent
	Timestamp time.Time `json:"timestamp"`
}

type AuditReader interface {
	AuditEntries(context.Context, int, int) ([]AuditEntry, error)
}

func ListAudit(ctx context.Context, reader AuditReader, actor Actor, limit, offset int) ([]AuditEntry, error) {
	if err := actor.Require(ReadAudit); err != nil {
		return nil, err
	}
	return reader.AuditEntries(ctx, limit, offset)
}
