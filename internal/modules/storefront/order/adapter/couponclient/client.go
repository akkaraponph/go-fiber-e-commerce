// Package couponclient adapts the marketing module's public contract to the order module's Coupons port.
package couponclient

import (
	"context"

	"github.com/google/uuid"
	marketingapi "github.com/refactorroom/go-fiber-e-commerce/internal/modules/engagement/marketing/api"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/storefront/order/port"
)

type client struct{ coupons marketingapi.Coupons }

func New(coupons marketingapi.Coupons) port.Coupons { return client{coupons: coupons} }

func (c client) Quote(ctx context.Context, code string, subtotal int64) (uuid.UUID, int64, error) {
	return c.coupons.Quote(ctx, code, subtotal)
}

func (c client) Apply(ctx context.Context, orderID, couponID uuid.UUID, discount int64) error {
	return c.coupons.Apply(ctx, orderID, couponID, discount)
}

func (c client) Cancel(ctx context.Context, orderID uuid.UUID) error {
	return c.coupons.Cancel(ctx, orderID)
}
