// Package checkout publishes order checkout as the api.Checkout contract.
package checkout

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	commerce "github.com/refactorroom/go-fiber-e-commerce/internal/application/domain/commerce"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/storefront/order/api"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/storefront/order/domain"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/storefront/order/port"
)

// Source is the order capability this adapter wraps.
type Source interface {
	CheckoutWithDetails(ctx context.Context, owner uuid.UUID, in port.CheckoutOptions) (*domain.Order, error)
}

type checkout struct{ source Source }

func New(source Source) api.Checkout { return checkout{source: source} }

func (c checkout) Checkout(ctx context.Context, owner uuid.UUID, couponCode string) (api.CheckoutResult, error) {
	o, err := c.source.CheckoutWithDetails(ctx, owner, port.CheckoutOptions{CouponCode: couponCode})
	switch {
	case errors.Is(err, port.ErrNoActiveCart), errors.Is(err, port.ErrEmptyCart):
		return api.CheckoutResult{}, api.ErrCartEmpty
	case errors.Is(err, domain.ErrInvalidLine):
		return api.CheckoutResult{}, fmt.Errorf("%w: %w", commerce.ErrInvalid, err)
	case err != nil:
		return api.CheckoutResult{}, err
	}
	return api.CheckoutResult{ID: o.ID, Status: string(o.Status), SubtotalMinor: o.SubtotalMinor,
		DiscountMinor: o.DiscountMinor, TotalMinor: o.TotalAmount}, nil
}
