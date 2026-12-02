package app

import (
	"github.com/gofiber/fiber/v3"
	"github.com/refactorroom/go-fiber-e-commerce/internal/adapters/http/middleware"
	"github.com/refactorroom/go-fiber-e-commerce/internal/adapters/http/routers"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/order"
	shoppingcart "github.com/refactorroom/go-fiber-e-commerce/internal/modules/shopping_cart"
	"github.com/refactorroom/go-fiber-e-commerce/pkg/configs"
	"gorm.io/gorm"
)

func AppContainer(app *fiber.App, db *gorm.DB) *fiber.App {
	v1 := app.Group("/v1")
	route := routers.NewRoute(v1)
	_ = route

	// Until real authentication exists, module routes answer 401 unless
	// DEV_AUTH=true, which trusts the X-User-ID header (development only).
	if configs.DEV_AUTH && configs.APP_ENV == "development" {
		v1.Use(middleware.DevAuth())
	}

	carts := shoppingcart.Register(v1, db)
	order.Register(v1, db, carts)
	return app
}
