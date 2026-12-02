package api

import (
	"context"

	"github.com/google/uuid"
)

// Coupons is the checkout-facing contract. Calls join the caller's transaction.
type Coupons interface {
	Quote(ctx context.Context, code string, subtotal int64) (couponID uuid.UUID, discount int64, err error)
	Apply(ctx context.Context, orderID, couponID uuid.UUID, discount int64) error
	Cancel(ctx context.Context, orderID uuid.UUID) error
}
