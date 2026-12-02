// Package ports declares the shopping-cart module's inbound and outbound ports.
package ports

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/shopping_cart/api"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/shopping_cart/domain"
)

var (
	ErrNotFound  = errors.New("cart not found")
	ErrNotActive = errors.New("cart is not active")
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

type Editor interface {
	Active(context.Context, uuid.UUID) (*domain.Cart, error)
	SetQuantity(context.Context, uuid.UUID, uuid.UUID, uuid.UUID, int) (*domain.CartItem, error)
	RemoveItem(context.Context, uuid.UUID, uuid.UUID, uuid.UUID) error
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
