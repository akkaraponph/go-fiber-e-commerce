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

// ProductSummary is the read model other modules and transports may show.
type ProductSummary struct {
	ID             uuid.UUID
	Name           string
	BasePriceMinor int64
}

// Listing lists products for read-only consumers. A nil category ID (uuid.Nil) means all categories.
type Listing interface {
	Products(ctx context.Context, categoryID uuid.UUID, limit, offset int) ([]ProductSummary, error)
}
