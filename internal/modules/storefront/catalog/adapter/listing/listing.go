// Package listing publishes the catalog's read-only product listing as the api.Listing contract.
package listing

import (
	"context"

	"github.com/google/uuid"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/storefront/catalog/api"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/storefront/catalog/domain"
)

// Source is the catalog capability this adapter wraps.
type Source interface {
	Products(ctx context.Context, category uuid.UUID, limit, offset int) ([]domain.Product, error)
}

type listing struct{ source Source }

func New(source Source) api.Listing { return listing{source: source} }

func (l listing) Products(ctx context.Context, category uuid.UUID, limit, offset int) ([]api.ProductSummary, error) {
	rows, err := l.source.Products(ctx, category, limit, offset)
	if err != nil {
		return nil, err
	}
	out := make([]api.ProductSummary, 0, len(rows))
	for _, p := range rows {
		out = append(out, api.ProductSummary{ID: p.ID, Name: p.Name, BasePriceMinor: p.BasePriceMinor})
	}
	return out, nil
}
