package database

import (
	"errors"
	"log"
	"os"
	"time"

	"github.com/refactorroom/go-fiber-e-commerce/pkg/configs"
	pgdriver "gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func NewDatabase(steps ...Migrator) (*gorm.DB, error) {
	if configs.DB_URL == "" {
		return nil, errors.New("DB_URL is required")
	}
	level := logger.Silent
	if configs.APP_DEBUG_MODE {
		level = logger.Info
	}
	db, err := gorm.Open(pgdriver.Open(configs.DB_URL), &gorm.Config{Logger: logger.New(
		log.New(os.Stderr, "", log.LstdFlags),
		logger.Config{LogLevel: level, ParameterizedQueries: true, SlowThreshold: 200 * time.Millisecond},
	)})
	if err != nil {
		return nil, err
	}
	if configs.DB_RUN_MIGRATION {
		if err := RunMigrations(db, steps...); err != nil {
			if conn, e := db.DB(); e == nil {
				_ = conn.Close()
			}
			return nil, err
		}
	}
	return db, nil
}
