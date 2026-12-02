package database

import (
	"github.com/refactorroom/go-fiber-e-commerce/internal/adapters/database/seeders"
	"gorm.io/gorm"
)

func helperDeleteInfo(db *gorm.DB) error {
	err := db.Exec("DELETE FROM users").Error
	if err != nil {
		return err
	}
	_ = db.Exec("SELECT setval(?, 1, false)", "users_id_seq").Error
	return nil
}

func RunSeeds(db *gorm.DB) {
	seeders.SeedUser(db)

}

func resetSeeder(db *gorm.DB) error {
	if err := helperDeleteInfo(db); err != nil {
		return err
	}
	return nil
}
