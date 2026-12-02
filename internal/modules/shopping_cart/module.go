// Package shoppingcart is the shopping-cart bounded context. Register wires
// its hexagon (persistence -> service -> HTTP) and returns the public Checkout
// contract for other modules.
package shoppingcart

import (
	"github.com/gofiber/fiber/v3"
	httpadapter "github.com/refactorroom/go-fiber-e-commerce/internal/modules/shopping_cart/adapters/http"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/shopping_cart/adapters/persistence"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/shopping_cart/api"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/shopping_cart/application/ports"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/shopping_cart/application/service"
	"gorm.io/gorm"
)

func Register(r fiber.Router, db *gorm.DB) api.Checkout {
	repo := persistence.NewCartRepository(db)
	svc := service.NewCartService(repo)
	httpadapter.NewCartHandler(svc).Register(r)
	return svc
}

// RegisterStoreCart wires catalog pricing and cart editing into the running app.
func RegisterStoreCart(r fiber.Router, db *gorm.DB, pricing ports.Pricing) api.Checkout {
	svc := service.NewStoreCartService(persistence.NewCartRepository(db), pricing)
	httpadapter.NewCartHandler(svc).Register(r)
	return svc
}
