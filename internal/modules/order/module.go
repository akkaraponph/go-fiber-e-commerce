// Package order is the order bounded context. Module wires its hexagon:
// persistence adapter -> service -> HTTP adapter.
package order

import (
	httpadapter "github.com/billowdev/go-fiber-e-commerce/internal/modules/order/adapters/http"
	"github.com/billowdev/go-fiber-e-commerce/internal/modules/order/adapters/persistence"
	"github.com/billowdev/go-fiber-e-commerce/internal/modules/order/application/service"
	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"
)

func Register(r fiber.Router, db *gorm.DB) {
	repo := persistence.NewOrderRepository(db)
	svc := service.NewOrderService(repo)
	httpadapter.NewOrderHandler(svc).Register(r)
}
