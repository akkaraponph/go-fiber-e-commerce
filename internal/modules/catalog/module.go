package catalog

import (
	"github.com/gofiber/fiber/v3"
	"github.com/refactorroom/go-fiber-e-commerce/internal/adapters/repository"
	"github.com/refactorroom/go-fiber-e-commerce/internal/adapters/transactors"
	"github.com/refactorroom/go-fiber-e-commerce/internal/core/commerce"
	httpadapter "github.com/refactorroom/go-fiber-e-commerce/internal/modules/catalog/adapters/http"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/catalog/adapters/persistence"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/catalog/application/ports"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/catalog/application/service"
	"gorm.io/gorm"
)

func Register(r fiber.Router, db *gorm.DB) ports.Catalog {
	store := repository.Store{DB: db}
	svc := service.New(persistence.Repository{Store: store}, transactors.NewTransactorRepo(db), commerce.NewAuditRecorder(store))
	httpadapter.Register(r, svc)
	return svc
}
