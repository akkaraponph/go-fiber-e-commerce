package reviews

import (
	"github.com/gofiber/fiber/v3"
	"github.com/refactorroom/go-fiber-e-commerce/internal/adapters/repository"
	"github.com/refactorroom/go-fiber-e-commerce/internal/adapters/transactors"
	"github.com/refactorroom/go-fiber-e-commerce/internal/core/commerce"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/order/api"
	httpadapter "github.com/refactorroom/go-fiber-e-commerce/internal/modules/reviews/adapters/http"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/reviews/adapters/persistence"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/reviews/application/service"
	"gorm.io/gorm"
)

func Register(r fiber.Router, db *gorm.DB, orders api.Purchases) {
	store := repository.Store{DB: db}
	svc := service.New(persistence.Repository{Store: store}, orders, transactors.NewTransactorRepo(db), commerce.NewAuditRecorder(store))
	httpadapter.Register(r, svc)
}
