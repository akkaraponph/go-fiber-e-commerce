// Package cartclient adapts the shopping-cart module's public contract to the
// order module's CartReader port.
package cartclient

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/order/application/ports"
	cartapi "github.com/refactorroom/go-fiber-e-commerce/internal/modules/shopping_cart/api"
)

type client struct{ carts cartapi.Checkout }

func New(carts cartapi.Checkout) ports.CartReader { return &client{carts: carts} }

func (c *client) CheckoutActiveCart(ctx context.Context, owner uuid.UUID) ([]ports.CartLine, error) {
	snap, err := c.carts.CheckoutActive(ctx, owner)
	if err != nil {
		if errors.Is(err, cartapi.ErrNoActiveCart) {
			return nil, ports.ErrNoActiveCart
		}
		return nil, err
	}
	out := make([]ports.CartLine, 0, len(snap.Lines))
	for _, l := range snap.Lines {
		out = append(out, ports.CartLine{ProductID: l.ProductID, VariantID: l.VariantID, Quantity: l.Quantity, UnitPriceMinor: l.UnitPriceMinor})
	}
	return out, nil
}
