package port

import (
	"context"

	"github.com/google/uuid"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/storefront/shopping_cart/domain"
)

// CartRepository is the outbound port.
type CartRepository interface {
	Create(ctx context.Context, c *domain.Cart) error
	// FindByID returns the cart with its items, or ErrNotFound.
	FindByID(ctx context.Context, id uuid.UUID) (*domain.Cart, error)
	// AddItem stores the item, merging quantity into an existing line for the
	// same product and variant. It returns ErrNotFound if the cart is missing
	// and ErrNotActive if it is not active.
	AddItem(ctx context.Context, item *domain.CartItem) error
	// CheckoutActive atomically completes the user's newest active cart and
	// returns it with its items, or api.ErrNoActiveCart.
	CheckoutActive(ctx context.Context, userID uuid.UUID) (*domain.Cart, error)
}

type EditableRepository interface {
	CartRepository
	FindActive(context.Context, uuid.UUID) (*domain.Cart, error)
	SetQuantity(context.Context, uuid.UUID, uuid.UUID, int) (*domain.CartItem, error)
	RemoveItem(context.Context, uuid.UUID, uuid.UUID) error
}

type Pricing interface {
	Price(context.Context, uuid.UUID, uuid.UUID) (int64, error)
}
