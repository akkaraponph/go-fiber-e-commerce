// Package shoppingcart is the shopping-cart bounded context. Register wires
// its hexagon: persistence adapter -> service -> HTTP adapter.
package shoppingcart

import (
	httpadapter "github.com/billowdev/go-fiber-e-commerce/internal/modules/shopping_cart/adapters/http"
	"github.com/billowdev/go-fiber-e-commerce/internal/modules/shopping_cart/adapters/persistence"
	"github.com/billowdev/go-fiber-e-commerce/internal/modules/shopping_cart/application/service"
	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"
)

func Register(r fiber.Router, db *gorm.DB) {
	repo := persistence.NewCartRepository(db)
	svc := service.NewCartService(repo)
	httpadapter.NewCartHandler(svc).Register(r)
}
