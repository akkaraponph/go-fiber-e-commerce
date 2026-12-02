package database

import (
	userDomain "github.com/refactorroom/go-fiber-e-commerce/internal/core/domain/core/user"
	orderPersistence "github.com/refactorroom/go-fiber-e-commerce/internal/modules/order/adapters/persistence"
	cartPersistence "github.com/refactorroom/go-fiber-e-commerce/internal/modules/shopping_cart/adapters/persistence"
	"gorm.io/gorm"
)

func RunMigrations(db *gorm.DB) error {
	err := db.Transaction(func(tx *gorm.DB) error {
		err := db.Exec("CREATE EXTENSION IF NOT EXISTS \"uuid-ossp\";").Error
		if err != nil {
			return err
		}

		err = tx.AutoMigrate(
			&userDomain.User{},
			&orderPersistence.OrderModel{},
			&orderPersistence.OrderItemModel{},
			&cartPersistence.CartModel{},
			&cartPersistence.CartItemModel{},
		)
		if err != nil {
			return err
		}

		return err
	})

	return err
}
