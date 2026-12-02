package transactors

import (
	"context"

	"gorm.io/gorm"
)

type TransactorImpl struct {
	db *gorm.DB
}

// WithinTransaction runs the provided function within a transaction context.
// The transaction is committed if the function returns nil, and rolled back if it
// returns an error or panics.
func (d *TransactorImpl) WithinTransaction(ctx context.Context, tFunc func(ctx context.Context) error) error {
	// gorm's Transaction commits on nil, and rolls back on error or panic. If ctx
	// already carries a transaction, run inside it (savepoint) so nesting is safe.
	return HelperExtractTx(ctx, d.db).WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		return tFunc(InjectTx(ctx, tx))
	})
}

// IDatabaseTransactor is the only capability callers use: run work in one transaction.
type IDatabaseTransactor interface {
	WithinTransaction(context.Context, func(ctx context.Context) error) error
}

func NewTransactorRepo(db *gorm.DB) IDatabaseTransactor {
	return &TransactorImpl{db: db}
}
