// Package order is the order bounded context. Register wires its hexagon:
// persistence + cart client + transactor -> service -> HTTP adapter.
package order

import (
	"github.com/gofiber/fiber/v3"
	"github.com/refactorroom/go-fiber-e-commerce/internal/adapters/http/route"
	commerceports "github.com/refactorroom/go-fiber-e-commerce/internal/application/ports/commerce"
	marketing "github.com/refactorroom/go-fiber-e-commerce/internal/modules/engagement/marketing/api"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/storefront/order/adapter/cartclient"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/storefront/order/adapter/catalogclient"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/storefront/order/adapter/couponclient"
	httpadapter "github.com/refactorroom/go-fiber-e-commerce/internal/modules/storefront/order/adapter/http"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/storefront/order/adapter/payment"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/storefront/order/adapter/repository"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/storefront/order/adapter/repository/models"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/storefront/order/application"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/storefront/order/port"
	cartapi "github.com/refactorroom/go-fiber-e-commerce/internal/modules/storefront/shopping_cart/api"
	"github.com/refactorroom/go-fiber-e-commerce/internal/platform/database/postgres"
	"gorm.io/gorm"
)

func Register(r fiber.Router, store postgres.Store, tx commerceports.Transactor, carts cartapi.Checkout) {
	repo := repository.NewOrderRepository(store)
	svc := application.NewOrderService(repo, cartclient.New(carts), tx)
	route.Mount(r, httpadapter.New(svc).Routes()...)
}

// RegisterStorefront wires the order workflow and exposes its application port.
func RegisterStorefront(r fiber.Router, store postgres.Store, tx commerceports.Transactor, audit commerceports.Auditor, carts cartapi.Checkout, catalog catalogclient.Provider, coupons marketing.Coupons) port.Storefront {
	svc := application.NewStorefront(repository.NewOrderRepository(store), cartclient.New(carts),
		tx, repository.DetailsRepository{Store: store}, catalogclient.New(catalog), couponclient.New(coupons), payment.Demo{}, audit)
	route.Mount(r, httpadapter.NewStorefront(svc).Routes()...)
	return svc
}

// Migrate creates the order tables owned by this module.
func Migrate(tx *gorm.DB) error {
	return tx.AutoMigrate(&models.OrderModel{}, &models.OrderItemModel{})
}
