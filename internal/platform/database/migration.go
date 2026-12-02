package database

import (
	_ "embed"

	"gorm.io/gorm"
)

//go:embed models/schema.sql
var schema string

// Migrator is one module-owned migration step, run inside the shared migration transaction.
type Migrator func(tx *gorm.DB) error

// RunMigrations runs the steps in order under an advisory lock in one transaction, then applies models/schema.sql.
func RunMigrations(db *gorm.DB, steps ...Migrator) error {
	return db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Exec(`SELECT pg_advisory_xact_lock(83145031)`).Error; err != nil {
			return err
		}
		if err := tx.Exec(`CREATE EXTENSION IF NOT EXISTS "uuid-ossp"`).Error; err != nil {
			return err
		}
		for _, step := range steps {
			if err := step(tx); err != nil {
				return err
			}
		}
		return tx.Exec(schema).Error
	})
}
