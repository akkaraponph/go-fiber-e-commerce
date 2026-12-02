package marketing

import (
	"github.com/gofiber/fiber/v3"
	"github.com/refactorroom/go-fiber-e-commerce/internal/adapters/repository"
	"github.com/refactorroom/go-fiber-e-commerce/internal/adapters/transactors"
	"github.com/refactorroom/go-fiber-e-commerce/internal/core/commerce"
	httpadapter "github.com/refactorroom/go-fiber-e-commerce/internal/modules/marketing/adapters/http"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/marketing/adapters/persistence"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/marketing/api"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/marketing/application/service"
	"gorm.io/gorm"
)

func Register(r fiber.Router, db *gorm.DB) api.Coupons {
	store := repository.Store{DB: db}
	svc := service.New(persistence.Repository{Store: store}, transactors.NewTransactorRepo(db), commerce.NewAuditRecorder(store))
	httpadapter.Register(r, svc)
	return svc
}
