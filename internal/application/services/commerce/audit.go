// Package service implements the shared audit use cases.
package service

import (
	"context"
	"strings"

	"github.com/google/uuid"
	domain "github.com/refactorroom/go-fiber-e-commerce/internal/application/domain/commerce"
	ports "github.com/refactorroom/go-fiber-e-commerce/internal/application/ports/commerce"
)

// AuditRecorder validates the fields common to all recorded mutations.
type AuditRecorder struct {
	writer ports.AuditWriter
}

func NewAuditRecorder(writer ports.AuditWriter) AuditRecorder {
	return AuditRecorder{writer: writer}
}

// Record validates the event and writes it within the caller's transaction, if any.
// The caller owns the action, description, and decision to record the mutation.
func (r AuditRecorder) Record(ctx context.Context, event domain.AuditEvent) error {
	if event.EntityID == uuid.Nil || event.UserID == uuid.Nil ||
		strings.TrimSpace(event.EntityType) == "" || strings.TrimSpace(event.Action) == "" {
		return domain.ErrInvalid
	}
	return r.writer.WriteAudit(ctx, event)
}

// ListAudit requires the audit:read permission before consulting the reader.
func ListAudit(ctx context.Context, reader ports.AuditReader, actor domain.Actor, limit, offset int) ([]domain.AuditEntry, error) {
	if err := actor.Require(domain.ReadAudit); err != nil {
		return nil, err
	}
	return reader.AuditEntries(ctx, limit, offset)
}

var _ ports.Auditor = AuditRecorder{}
