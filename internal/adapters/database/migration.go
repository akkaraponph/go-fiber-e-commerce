package database

import (
	userDomain "github.com/billowdev/go-fiber-e-commerce/internal/core/domain/core/user"
	orderDomain "github.com/billowdev/go-fiber-e-commerce/internal/modules/order/domain"
	cartDomain "github.com/billowdev/go-fiber-e-commerce/internal/modules/shopping_cart/domain"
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
			&orderDomain.Order{},
			&cartDomain.Cart{},
			&cartDomain.CartItem{},
		)
		if err != nil {
			return err
		}

		return err
	})

	return err
}
