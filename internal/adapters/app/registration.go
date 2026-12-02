package app

import (
	"github.com/gofiber/fiber/v3"
	graphqladapter "github.com/refactorroom/go-fiber-e-commerce/internal/adapters/graphql"
	"github.com/refactorroom/go-fiber-e-commerce/internal/adapters/http/middleware"
	"github.com/refactorroom/go-fiber-e-commerce/internal/adapters/repository"
	"github.com/refactorroom/go-fiber-e-commerce/internal/adapters/web"
	"github.com/refactorroom/go-fiber-e-commerce/internal/core/accounts"
	"github.com/refactorroom/go-fiber-e-commerce/internal/core/commerce"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/catalog"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/marketing"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/order"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/reviews"
	shoppingcart "github.com/refactorroom/go-fiber-e-commerce/internal/modules/shopping_cart"
	"gorm.io/gorm"
)

// Register connects the module ports and mounts their Fiber adapters.
func Register(app *fiber.App, db *gorm.DB, identity *accounts.Module) {
	app.Get("/health", func(c fiber.Ctx) error {
		sqlDB, err := db.DB()
		if err == nil {
			err = sqlDB.PingContext(c.Context())
		}
		if err != nil {
			return web.Error(commerce.ErrUnavailable)
		}
		return c.JSON(fiber.Map{"status": "ok"})
	})
	v1 := app.Group("/v1")
	identity.Register(v1)
	products := catalog.Register(v1, db)
	coupons := marketing.Register(v1, db)
	carts := shoppingcart.RegisterStoreCart(v1, db, products)
	orders := order.RegisterStorefront(v1, db, carts, products, coupons)
	v1.Post("/graphql", graphqladapter.Handler(products, orders))
	reviews.Register(v1, db, orders)

	audit := repository.Store{DB: db}
	v1.Get("/admin/audit", middleware.RequireUser(), func(c fiber.Ctx) error {
		limit, offset := web.Page(c)
		rows, err := commerce.ListAudit(c.Context(), audit, web.Actor(c), limit, offset)
		return web.Reply(c, 200, rows, err)
	})
}
