package catalog

import (
	"github.com/gofiber/fiber/v3"
	"github.com/refactorroom/go-fiber-e-commerce/internal/adapters/http/route"
	commerceports "github.com/refactorroom/go-fiber-e-commerce/internal/application/ports/commerce"
	httpadapter "github.com/refactorroom/go-fiber-e-commerce/internal/modules/storefront/catalog/adapter/http"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/storefront/catalog/adapter/repository"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/storefront/catalog/application"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/storefront/catalog/port"
	"github.com/refactorroom/go-fiber-e-commerce/internal/platform/database/postgres"
)

func Register(r fiber.Router, store postgres.Store, tx commerceports.Transactor, audit commerceports.Auditor) port.Catalog {
	svc := application.NewCatalogService(repository.Repository{Store: store}, tx, audit)
	route.Mount(r, httpadapter.New(svc).Routes()...)
	return svc
}
