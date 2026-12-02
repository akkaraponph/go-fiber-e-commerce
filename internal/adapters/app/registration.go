package app

import (
	"github.com/billowdev/go-fiber-e-commerce/internal/adapters/http/routers"
	"github.com/billowdev/go-fiber-e-commerce/internal/modules/order"
	shoppingcart "github.com/billowdev/go-fiber-e-commerce/internal/modules/shopping_cart"
	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"
)

func AppContainer(app *fiber.App, db *gorm.DB) *fiber.App {
	v1 := app.Group("/v1")
	route := routers.NewRoute(v1)
	_ = route

	order.Register(v1, db)
	shoppingcart.Register(v1, db)
	return app
}
