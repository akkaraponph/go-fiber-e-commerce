package commerce

import (
	"context"
	"strings"

	"github.com/google/uuid"
)

// AuditWriter persists an audit event using the caller's context.
type AuditWriter interface {
	WriteAudit(context.Context, AuditEvent) error
}

// AuditRecorder validates the fields common to all recorded mutations.
type AuditRecorder struct {
	writer AuditWriter
}

func NewAuditRecorder(writer AuditWriter) AuditRecorder {
	return AuditRecorder{writer: writer}
}

// Record validates the event and writes it within the caller's transaction, if any.
// The caller owns the action, description, and decision to record the mutation.
func (r AuditRecorder) Record(ctx context.Context, event AuditEvent) error {
	if event.EntityID == uuid.Nil || event.UserID == uuid.Nil ||
		strings.TrimSpace(event.EntityType) == "" || strings.TrimSpace(event.Action) == "" {
		return ErrInvalid
	}
	return r.writer.WriteAudit(ctx, event)
}
