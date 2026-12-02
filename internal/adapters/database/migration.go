package database

import (
	_ "embed"

	accountsPersistence "github.com/refactorroom/go-fiber-e-commerce/internal/modules/accounts/adapters/persistence"
	orderPersistence "github.com/refactorroom/go-fiber-e-commerce/internal/modules/order/adapters/persistence"
	cartPersistence "github.com/refactorroom/go-fiber-e-commerce/internal/modules/shopping_cart/adapters/persistence"
	"gorm.io/gorm"
)

//go:embed schema.sql
var schema string

func RunMigrations(db *gorm.DB) error {
	return db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Exec(`SELECT pg_advisory_xact_lock(83145031)`).Error; err != nil {
			return err
		}
		if err := tx.Exec(`CREATE EXTENSION IF NOT EXISTS "uuid-ossp"`).Error; err != nil {
			return err
		}
		if err := tx.AutoMigrate(&accountsPersistence.UserModel{}, &orderPersistence.OrderModel{},
			&orderPersistence.OrderItemModel{}, &cartPersistence.CartModel{}, &cartPersistence.CartItemModel{}); err != nil {
			return err
		}
		return tx.Exec(schema).Error
	})
}
