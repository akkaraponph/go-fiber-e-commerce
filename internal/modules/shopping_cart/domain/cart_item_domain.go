package domain

import (
	"time"

	"github.com/google/uuid"
)

// CartItem is a line in a cart. VariantID is uuid.Nil when the product has no
// variant. Money is in minor currency units (e.g. cents, satang).
type CartItem struct {
	ID             uuid.UUID `json:"id"`
	CartID         uuid.UUID `json:"cart_id"`
	ProductID      uuid.UUID `json:"product_id"`
	VariantID      uuid.UUID `json:"variant_id"`
	Quantity       int       `json:"quantity"`
	UnitPriceMinor int64     `json:"unit_price_minor"`
	DiscountMinor  int64     `json:"discount_minor"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}
