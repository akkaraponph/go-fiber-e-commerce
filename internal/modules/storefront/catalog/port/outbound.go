package port

import (
	"context"

	"github.com/google/uuid"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/storefront/catalog/domain"
)

type Repository interface {
	Categories(context.Context, int, int) ([]domain.Category, error)
	InsertCategory(context.Context, domain.Category) (domain.Category, error)
	Products(context.Context, uuid.UUID, int, int) ([]domain.Product, error)
	FindProduct(context.Context, uuid.UUID) (domain.Product, error)
	Images(context.Context, uuid.UUID) ([]domain.Image, error)
	Variants(context.Context, uuid.UUID) ([]domain.Variant, error)
	Inventory(context.Context, uuid.UUID) (domain.Inventory, error)
	InsertProduct(context.Context, domain.Product) (domain.Product, error)
	UpdateProduct(context.Context, domain.Product) (domain.Product, error)
	ArchiveProduct(context.Context, uuid.UUID) error
	InsertImage(context.Context, domain.Image) (domain.Image, error)
	InsertVariant(context.Context, domain.Variant) (domain.Variant, error)
	InitInventory(context.Context, uuid.UUID, int64) error
	ChangeStock(context.Context, uuid.UUID, int64) (domain.Inventory, error)
	Quote(context.Context, uuid.UUID, uuid.UUID) (int64, error)
}
