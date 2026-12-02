// Package ports declares the shopping-cart module's inbound and outbound ports.
package ports

import (
	"context"
	"errors"

	"github.com/billowdev/go-fiber-e-commerce/internal/modules/shopping_cart/domain"
	"github.com/google/uuid"
)

var ErrNotFound = errors.New("cart not found")

type CartService interface {
	Create(ctx context.Context, userID uuid.UUID) (*domain.Cart, error)
	GetByID(ctx context.Context, id uuid.UUID) (*domain.Cart, error)
	AddItem(ctx context.Context, cartID uuid.UUID, in AddItemInput) (*domain.CartItem, error)
}

type AddItemInput struct {
	ProductID uuid.UUID `json:"product_id"`
	VariantID uuid.UUID `json:"variant_id"`
	Quantity  int       `json:"quantity"`
	UnitPrice float64   `json:"unit_price"`
}

// CartRepository is the outbound port. Implementations return ErrNotFound
// when no cart matches.
type CartRepository interface {
	Create(ctx context.Context, c *domain.Cart) error
	FindByID(ctx context.Context, id uuid.UUID) (*domain.Cart, error)
	// AddItem stores the item, merging quantity into an existing line for the
	// same product and variant. It returns ErrNotFound if the cart is missing.
	AddItem(ctx context.Context, item *domain.CartItem) error
}
