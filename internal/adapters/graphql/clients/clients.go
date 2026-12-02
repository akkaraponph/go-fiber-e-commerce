// Package clients adapts module-published contracts to the GraphQL adapter's own ports.
package clients

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/refactorroom/go-fiber-e-commerce/internal/adapters/graphql"
	catalogapi "github.com/refactorroom/go-fiber-e-commerce/internal/modules/storefront/catalog/api"
	orderapi "github.com/refactorroom/go-fiber-e-commerce/internal/modules/storefront/order/api"
)

// Products implements graphql.ProductReader over the catalog's published listing.
type Products struct{ Listing catalogapi.Listing }

func (p Products) Products(ctx context.Context, category uuid.UUID, limit, offset int) ([]graphql.ProductView, error) {
	rows, err := p.Listing.Products(ctx, category, limit, offset)
	if err != nil {
		return nil, err
	}
	out := make([]graphql.ProductView, 0, len(rows))
	for _, r := range rows {
		out = append(out, graphql.ProductView{ID: r.ID, Name: r.Name, BasePriceMinor: r.BasePriceMinor})
	}
	return out, nil
}

// Checkout implements graphql.CartCheckout over the order module's published checkout.
type Checkout struct{ Orders orderapi.Checkout }

func (c Checkout) Checkout(ctx context.Context, owner uuid.UUID, couponCode string) (graphql.CheckoutView, error) {
	r, err := c.Orders.Checkout(ctx, owner, couponCode)
	if errors.Is(err, orderapi.ErrCartEmpty) {
		return graphql.CheckoutView{}, graphql.ErrCartEmpty
	}
	if err != nil {
		return graphql.CheckoutView{}, err
	}
	return graphql.CheckoutView{ID: r.ID, Status: r.Status, SubtotalMinor: r.SubtotalMinor,
		DiscountMinor: r.DiscountMinor, TotalMinor: r.TotalMinor}, nil
}
