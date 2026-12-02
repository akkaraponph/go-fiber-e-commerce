package ports

import (
	"context"

	"github.com/google/uuid"
	"github.com/refactorroom/go-fiber-e-commerce/internal/core/commerce"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/catalog/api"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/catalog/domain"
)

type ProductInput struct {
	Name           string    `json:"name"`
	Description    string    `json:"description"`
	CategoryID     uuid.UUID `json:"category_id"`
	BasePriceMinor int64     `json:"base_price_minor"`
	Quantity       int64     `json:"quantity"`
}

type Catalog interface {
	api.Pricing
	api.Stock
	Categories(context.Context, int, int) ([]domain.Category, error)
	CreateCategory(context.Context, commerce.Actor, string) (domain.Category, error)
	Products(context.Context, uuid.UUID, int, int) ([]domain.Product, error)
	Get(context.Context, uuid.UUID) (domain.Details, error)
	Create(context.Context, commerce.Actor, ProductInput) (domain.Product, error)
	Update(context.Context, commerce.Actor, uuid.UUID, ProductInput) (domain.Product, error)
	Archive(context.Context, commerce.Actor, uuid.UUID) error
	AddImage(context.Context, commerce.Actor, uuid.UUID, domain.Image) (domain.Image, error)
	AddVariant(context.Context, commerce.Actor, uuid.UUID, domain.Variant) (domain.Variant, error)
	Adjust(context.Context, commerce.Actor, uuid.UUID, int64) (domain.Inventory, error)
}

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
