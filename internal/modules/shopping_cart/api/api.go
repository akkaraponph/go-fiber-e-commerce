// Package api is the shopping-cart module's public contract for other modules.
// Other modules may import this package, never the cart's domain or adapters.
package api

import (
	"context"
	"errors"

	"github.com/google/uuid"
)

// ErrNoActiveCart means the user has no active cart.
var ErrNoActiveCart = errors.New("no active cart")

// Line is one cart line at checkout time. Prices are in minor currency units.
type Line struct {
	ProductID      uuid.UUID
	VariantID      uuid.UUID
	Quantity       int
	UnitPriceMinor int64
}

// Snapshot is a checked-out cart.
type Snapshot struct {
	CartID uuid.UUID
	Lines  []Line
}

// Checkout completes the user's active cart and returns what it contained.
type Checkout interface {
	// CheckoutActive marks the user's newest active cart completed and returns
	// its lines. It is atomic with respect to concurrent AddItem and
	// CheckoutActive calls, and joins a transaction carried by ctx so the caller
	// can roll the completion back. It returns ErrNoActiveCart if there is none.
	CheckoutActive(ctx context.Context, userID uuid.UUID) (Snapshot, error)
}
