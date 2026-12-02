// Package audit is the PostgreSQL adapter for the shared commerce audit ports.
package audit

import (
	"context"

	commerce "github.com/refactorroom/go-fiber-e-commerce/internal/application/domain/commerce"
	commerceports "github.com/refactorroom/go-fiber-e-commerce/internal/application/ports/commerce"
	"github.com/refactorroom/go-fiber-e-commerce/internal/platform/database/postgres"
)

// Store persists and reads audit entries. Calls join a transaction carried by ctx.
type Store struct{ postgres.Store }

func (s Store) WriteAudit(ctx context.Context, e commerce.AuditEvent) error {
	return s.Exec(ctx, `INSERT INTO change_logs (entity_type, entity_id, action, user_id, description)
		VALUES (?,?,?,?,?)`, e.EntityType, e.EntityID, e.Action, e.UserID, e.Description)
}

func (s Store) AuditEntries(ctx context.Context, limit, offset int) ([]commerce.AuditEntry, error) {
	return postgres.Many[commerce.AuditEntry](s.Store, ctx, `SELECT * FROM change_logs ORDER BY timestamp DESC,id LIMIT ? OFFSET ?`, limit, offset)
}

var (
	_ commerceports.AuditWriter = Store{}
	_ commerceports.AuditReader = Store{}
)
