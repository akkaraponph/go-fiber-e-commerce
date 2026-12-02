// Package transactor is the PostgreSQL adapter for the shared commerce Transactor port.
package transactor

import (
	"context"

	commerceports "github.com/refactorroom/go-fiber-e-commerce/internal/application/ports/commerce"
	"github.com/refactorroom/go-fiber-e-commerce/internal/platform/database/postgres"
	"gorm.io/gorm"
)

// Store runs callbacks inside a PostgreSQL transaction carried by context.
type Store struct{ postgres.Store }

// WithinTransaction runs fn inside a database transaction carried in ctx.
// Nested calls join the active transaction via GORM savepoints.
func (s Store) WithinTransaction(ctx context.Context, fn func(context.Context) error) error {
	return s.Conn(ctx).Transaction(func(tx *gorm.DB) error {
		return fn(postgres.WithTx(ctx, tx))
	})
}

var _ commerceports.Transactor = Store{}
