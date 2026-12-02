// Package cartclient adapts the shopping-cart module's public contract to the
// order module's CartReader port.
package cartclient

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/storefront/order/port"
	cartapi "github.com/refactorroom/go-fiber-e-commerce/internal/modules/storefront/shopping_cart/api"
)

type client struct{ carts cartapi.Checkout }

func New(carts cartapi.Checkout) port.CartReader { return &client{carts: carts} }

func (c *client) CheckoutActiveCart(ctx context.Context, owner uuid.UUID) ([]port.CartLine, error) {
	snap, err := c.carts.CheckoutActive(ctx, owner)
	if err != nil {
		if errors.Is(err, cartapi.ErrNoActiveCart) {
			return nil, port.ErrNoActiveCart
		}
		return nil, err
	}
	out := make([]port.CartLine, 0, len(snap.Lines))
	for _, l := range snap.Lines {
		out = append(out, port.CartLine{ProductID: l.ProductID, VariantID: l.VariantID, Quantity: l.Quantity, UnitPriceMinor: l.UnitPriceMinor})
	}
	return out, nil
}
