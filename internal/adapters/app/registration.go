package app

import (
	"context"

	"github.com/gofiber/fiber/v3"
	graphqladapter "github.com/refactorroom/go-fiber-e-commerce/internal/adapters/graphql"
	graphqlclients "github.com/refactorroom/go-fiber-e-commerce/internal/adapters/graphql/clients"
	"github.com/refactorroom/go-fiber-e-commerce/internal/adapters/http/route"
	"github.com/refactorroom/go-fiber-e-commerce/internal/adapters/http/routers"
	commerceports "github.com/refactorroom/go-fiber-e-commerce/internal/application/ports/commerce"
	commerceservice "github.com/refactorroom/go-fiber-e-commerce/internal/application/services/commerce"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/engagement/marketing"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/engagement/reviews"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/identity/accounts"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/storefront/catalog"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/storefront/catalog/adapter/listing"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/storefront/order"
	checkoutapi "github.com/refactorroom/go-fiber-e-commerce/internal/modules/storefront/order/adapter/checkout"
	shoppingcart "github.com/refactorroom/go-fiber-e-commerce/internal/modules/storefront/shopping_cart"
	"github.com/refactorroom/go-fiber-e-commerce/internal/platform/database"
	"github.com/refactorroom/go-fiber-e-commerce/internal/platform/database/postgres"
	auditstore "github.com/refactorroom/go-fiber-e-commerce/internal/platform/database/postgres/audit"
	txstore "github.com/refactorroom/go-fiber-e-commerce/internal/platform/database/postgres/transactor"
	"github.com/refactorroom/go-fiber-e-commerce/internal/platform/tasks/riverqueue"
	"gorm.io/gorm"
)

// Infra is the shared infrastructure, built once and injected into every module.
type Infra struct {
	Store      postgres.Store
	Transactor commerceports.Transactor
	Audit      commerceports.Auditor
	Audits     commerceports.AuditReader
}

// NewInfra builds the store, transactor, and audit recorder and reader over db.
func NewInfra(db *gorm.DB) Infra {
	store := postgres.Store{DB: db}
	audits := auditstore.Store{Store: store}
	return Infra{
		Store:      store,
		Transactor: txstore.Store{Store: store},
		Audit:      commerceservice.NewAuditRecorder(audits),
		Audits:     audits,
	}
}

// Register connects the module ports and mounts their Fiber adapters.
func Register(app *fiber.App, infra Infra, identity *accounts.Module) {
	route.Mount(app, routers.Health(func(ctx context.Context) error {
		sqlDB, err := infra.Store.DB.DB()
		if err != nil {
			return err
		}
		return sqlDB.PingContext(ctx)
	}))
	v1 := app.Group("/v1")
	identity.Register(v1)
	products := catalog.Register(v1, infra.Store, infra.Transactor, infra.Audit)
	coupons := marketing.Register(v1, infra.Store, infra.Transactor, infra.Audit)
	carts := shoppingcart.RegisterStoreCart(v1, infra.Store, products)
	orders := order.RegisterStorefront(v1, infra.Store, infra.Transactor, infra.Audit, carts, products, coupons)
	v1.Post("/graphql", graphqladapter.Handler(
		graphqlclients.Products{Listing: listing.New(products)},
		graphqlclients.Checkout{Orders: checkoutapi.New(orders)}))
	reviews.Register(v1, infra.Store, infra.Transactor, infra.Audit, orders)
	route.Mount(v1, routers.Audit(infra.Audits))
}

// Migrations lists the module-owned migration steps in dependency order.
func Migrations() []database.Migrator {
	return []database.Migrator{accounts.Migrate, order.Migrate, shoppingcart.Migrate, riverqueue.Migrate}
}
