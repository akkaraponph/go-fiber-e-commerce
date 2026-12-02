package api

import (
	"context"
	"errors"

	"github.com/google/uuid"
)

// ErrCartEmpty means the buyer has no active cart or the cart has no items.
var ErrCartEmpty = errors.New("no items in the active cart")

// CheckoutResult is the placed order as seen by transports. Amounts are minor currency units.
type CheckoutResult struct {
	ID            uuid.UUID
	Status        string
	SubtotalMinor int64
	DiscountMinor int64
	TotalMinor    int64
}

// Checkout places an order from the owner's active cart. An empty couponCode means no coupon.
// It returns ErrCartEmpty for an empty or missing cart; other errors keep their commerce meaning.
type Checkout interface {
	Checkout(ctx context.Context, owner uuid.UUID, couponCode string) (CheckoutResult, error)
}
