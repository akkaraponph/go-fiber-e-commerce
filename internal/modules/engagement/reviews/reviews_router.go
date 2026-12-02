package reviews

import (
	"github.com/gofiber/fiber/v3"
	"github.com/refactorroom/go-fiber-e-commerce/internal/adapters/http/route"
	commerceports "github.com/refactorroom/go-fiber-e-commerce/internal/application/ports/commerce"
	httpadapter "github.com/refactorroom/go-fiber-e-commerce/internal/modules/engagement/reviews/adapter/http"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/engagement/reviews/adapter/purchaseclient"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/engagement/reviews/adapter/repository"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/engagement/reviews/application"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/storefront/order/api"
	"github.com/refactorroom/go-fiber-e-commerce/internal/platform/database/postgres"
)

func Register(r fiber.Router, store postgres.Store, tx commerceports.Transactor, audit commerceports.Auditor, orders api.Purchases) {
	svc := application.NewReviewService(repository.Repository{Store: store}, purchaseclient.New(orders), tx, audit)
	route.Mount(r, httpadapter.New(svc).Routes()...)
}
