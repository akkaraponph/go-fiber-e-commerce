// Package order is the order bounded context. Register wires its hexagon:
// persistence + cart client + transactor -> service -> HTTP adapter.
package order

import (
	"github.com/gofiber/fiber/v3"
	"github.com/refactorroom/go-fiber-e-commerce/internal/adapters/repository"
	"github.com/refactorroom/go-fiber-e-commerce/internal/adapters/transactors"
	"github.com/refactorroom/go-fiber-e-commerce/internal/core/commerce"
	marketing "github.com/refactorroom/go-fiber-e-commerce/internal/modules/marketing/api"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/order/adapters/cartclient"
	httpadapter "github.com/refactorroom/go-fiber-e-commerce/internal/modules/order/adapters/http"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/order/adapters/payment"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/order/adapters/persistence"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/order/application/ports"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/order/application/service"
	cartapi "github.com/refactorroom/go-fiber-e-commerce/internal/modules/shopping_cart/api"
	"gorm.io/gorm"
)

func Register(r fiber.Router, db *gorm.DB, carts cartapi.Checkout) {
	repo := persistence.NewOrderRepository(db)
	svc := service.NewOrderService(repo, cartclient.New(carts), transactors.NewTransactorRepo(db))
	httpadapter.NewOrderHandler(svc).Register(r)
}

// RegisterStorefront wires the order workflow and exposes its application port.
func RegisterStorefront(r fiber.Router, db *gorm.DB, carts cartapi.Checkout, catalog service.Catalog, coupons marketing.Coupons) ports.Storefront {
	store := repository.Store{DB: db}
	svc := service.NewStorefront(persistence.NewOrderRepository(db), cartclient.New(carts),
		transactors.NewTransactorRepo(db), persistence.DetailsRepository{Store: store}, catalog, coupons, payment.Demo{}, commerce.NewAuditRecorder(store))
	httpadapter.NewOrderHandler(svc).Register(r)
	return svc
}
