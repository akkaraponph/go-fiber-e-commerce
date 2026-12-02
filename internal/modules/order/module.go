// Package order is the order bounded context. Register wires its hexagon:
// persistence + cart client + transactor -> service -> HTTP adapter.
package order

import (
	"github.com/gofiber/fiber/v3"
	"github.com/refactorroom/go-fiber-e-commerce/internal/adapters/transactors"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/order/adapters/cartclient"
	httpadapter "github.com/refactorroom/go-fiber-e-commerce/internal/modules/order/adapters/http"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/order/adapters/persistence"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/order/application/service"
	cartapi "github.com/refactorroom/go-fiber-e-commerce/internal/modules/shopping_cart/api"
	"gorm.io/gorm"
)

func Register(r fiber.Router, db *gorm.DB, carts cartapi.Checkout) {
	repo := persistence.NewOrderRepository(db)
	svc := service.NewOrderService(repo, cartclient.New(carts), transactors.NewTransactorRepo(db))
	httpadapter.NewOrderHandler(svc).Register(r)
}
