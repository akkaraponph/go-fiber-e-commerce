// Package ports declares the shared outbound contracts that adapters implement.
package ports

import (
	"context"

	domain "github.com/refactorroom/go-fiber-e-commerce/internal/application/domain/commerce"
)

// Transactor runs fn in a transaction carried by the context it passes on.
type Transactor interface {
	WithinTransaction(context.Context, func(context.Context) error) error
}

// Auditor records an audit event.
type Auditor interface {
	Record(context.Context, domain.AuditEvent) error
}

// AuditWriter persists an audit event using the caller's context.
type AuditWriter interface {
	WriteAudit(context.Context, domain.AuditEvent) error
}

// AuditReader returns audit entries for a page.
type AuditReader interface {
	AuditEntries(context.Context, int, int) ([]domain.AuditEntry, error)
}
