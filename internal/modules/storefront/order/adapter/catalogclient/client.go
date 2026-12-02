// Package catalogclient adapts the catalog module's public contract to the order module's Catalog port.
package catalogclient

import (
	"context"

	"github.com/google/uuid"
	catalogapi "github.com/refactorroom/go-fiber-e-commerce/internal/modules/storefront/catalog/api"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/storefront/order/port"
)

// Provider is the catalog contract this client consumes.
type Provider interface {
	catalogapi.Pricing
	catalogapi.Stock
}

type client struct{ catalog Provider }

func New(catalog Provider) port.Catalog { return client{catalog: catalog} }

func (c client) Price(ctx context.Context, productID, variantID uuid.UUID) (int64, error) {
	return c.catalog.Price(ctx, productID, variantID)
}

func (c client) Reserve(ctx context.Context, productID uuid.UUID, quantity int) error {
	return c.catalog.Reserve(ctx, productID, quantity)
}

func (c client) Release(ctx context.Context, productID uuid.UUID, quantity int) error {
	return c.catalog.Release(ctx, productID, quantity)
}
