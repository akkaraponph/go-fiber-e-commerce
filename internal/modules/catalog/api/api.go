// Package api exposes catalog use cases to other modules.
package api

import (
	"context"

	"github.com/google/uuid"
)

type Pricing interface {
	Price(ctx context.Context, productID, variantID uuid.UUID) (int64, error)
}

type Stock interface {
	Reserve(ctx context.Context, productID uuid.UUID, quantity int) error
	Release(ctx context.Context, productID uuid.UUID, quantity int) error
}
