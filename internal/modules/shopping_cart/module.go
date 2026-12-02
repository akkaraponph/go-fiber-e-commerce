// Package shoppingcart is the shopping-cart bounded context. Register wires
// its hexagon (persistence -> service -> HTTP) and returns the public Checkout
// contract for other modules.
package shoppingcart

import (
	httpadapter "github.com/akkaraponph/go-fiber-e-commerce/internal/modules/shopping_cart/adapters/http"
	"github.com/akkaraponph/go-fiber-e-commerce/internal/modules/shopping_cart/adapters/persistence"
	"github.com/akkaraponph/go-fiber-e-commerce/internal/modules/shopping_cart/api"
	"github.com/akkaraponph/go-fiber-e-commerce/internal/modules/shopping_cart/application/service"
	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"
)

func Register(r fiber.Router, db *gorm.DB) api.Checkout {
	repo := persistence.NewCartRepository(db)
	svc := service.NewCartService(repo)
	httpadapter.NewCartHandler(svc).Register(r)
	return svc
}
