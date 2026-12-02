package riverqueue

import (
	"database/sql"
	"errors"
	"fmt"

	"github.com/riverqueue/river/riverdriver/riverdatabasesql"
	"github.com/riverqueue/river/rivermigrate"
	"gorm.io/gorm"
)

// Migrate applies River's schema migrations inside the shared migration transaction.
// It satisfies database.Migrator and is idempotent.
func Migrate(tx *gorm.DB) error {
	sqlTx, ok := tx.Statement.ConnPool.(*sql.Tx)
	if !ok {
		return errors.New("river migrate: migration step must run inside a transaction")
	}
	migrator, err := rivermigrate.New(riverdatabasesql.New(nil), nil)
	if err != nil {
		return fmt.Errorf("river migrate: %w", err)
	}
	if _, err := migrator.MigrateTx(tx.Statement.Context, sqlTx, rivermigrate.DirectionUp, nil); err != nil {
		return fmt.Errorf("river migrate: %w", err)
	}
	return nil
}
