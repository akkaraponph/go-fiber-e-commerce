package domain

import (
	"time"

	"github.com/google/uuid"
)

// CartItem is a line in a cart. VariantID is uuid.Nil when the product has no variant.
type CartItem struct {
	ID              uuid.UUID `json:"id"`
	CartID          uuid.UUID `json:"cart_id"`
	ProductID       uuid.UUID `json:"product_id"`
	VariantID       uuid.UUID `json:"variant_id"`
	Quantity        int       `json:"quantity"`
	UnitPrice       float64   `json:"unit_price"`
	DiscountApplied float64   `json:"discount_applied"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}
