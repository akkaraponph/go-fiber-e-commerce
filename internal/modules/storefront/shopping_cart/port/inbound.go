package port

import (
	"context"

	"github.com/google/uuid"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/storefront/shopping_cart/api"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/storefront/shopping_cart/domain"
)

// CartService is the inbound port. Every method acts on behalf of actor and
// reports ErrNotFound for carts the actor does not own.
type CartService interface {
	Create(ctx context.Context, actor uuid.UUID) (*domain.Cart, error)
	GetByID(ctx context.Context, actor, id uuid.UUID) (*domain.Cart, error)
	AddItem(ctx context.Context, actor, cartID uuid.UUID, in AddItemInput) (*domain.CartItem, error)
	api.Checkout
}

type AddItemInput struct {
	ProductID      uuid.UUID `json:"product_id"`
	VariantID      uuid.UUID `json:"variant_id"`
	Quantity       int       `json:"quantity"`
	UnitPriceMinor int64     `json:"unit_price_minor"`
}

// EditableCartService is the cart service that also supports the editing endpoints.
type EditableCartService interface {
	CartService
	Editor
}

type Editor interface {
	Active(context.Context, uuid.UUID) (*domain.Cart, error)
	SetQuantity(context.Context, uuid.UUID, uuid.UUID, uuid.UUID, int) (*domain.CartItem, error)
	RemoveItem(context.Context, uuid.UUID, uuid.UUID, uuid.UUID) error
}
