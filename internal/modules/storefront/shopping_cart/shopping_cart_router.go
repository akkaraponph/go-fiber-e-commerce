// Package shoppingcart is the shopping-cart bounded context. Register wires
// its hexagon (persistence -> service -> HTTP) and returns the public Checkout
// contract for other modules.
package shoppingcart

import (
	"github.com/gofiber/fiber/v3"
	"github.com/refactorroom/go-fiber-e-commerce/internal/adapters/http/route"
	httpadapter "github.com/refactorroom/go-fiber-e-commerce/internal/modules/storefront/shopping_cart/adapter/http"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/storefront/shopping_cart/adapter/repository"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/storefront/shopping_cart/adapter/repository/models"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/storefront/shopping_cart/api"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/storefront/shopping_cart/application"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/storefront/shopping_cart/port"
	"github.com/refactorroom/go-fiber-e-commerce/internal/platform/database/postgres"
	"gorm.io/gorm"
)

func Register(r fiber.Router, store postgres.Store) api.Checkout {
	repo := repository.NewCartRepository(store)
	svc := application.NewCartService(repo)
	route.Mount(r, httpadapter.New(svc).Routes()...)
	return svc
}

// RegisterStoreCart wires catalog pricing and cart editing into the running app.
func RegisterStoreCart(r fiber.Router, store postgres.Store, pricing port.Pricing) api.Checkout {
	svc := application.NewStoreCartService(repository.NewCartRepository(store), pricing)
	route.Mount(r, httpadapter.NewEditable(svc).Routes()...)
	return svc
}

// Migrate creates the cart tables owned by this module.
func Migrate(tx *gorm.DB) error {
	return tx.AutoMigrate(&models.CartModel{}, &models.CartItemModel{})
}
