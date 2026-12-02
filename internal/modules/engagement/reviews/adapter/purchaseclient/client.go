// Package purchaseclient adapts the order module's public contract to the reviews module's Purchases port.
package purchaseclient

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/engagement/reviews/port"
	orderapi "github.com/refactorroom/go-fiber-e-commerce/internal/modules/storefront/order/api"
)

type client struct{ orders orderapi.Purchases }

func New(orders orderapi.Purchases) port.Purchases { return client{orders: orders} }

func (c client) DeliveredProduct(ctx context.Context, userID, productID uuid.UUID) (bool, error) {
	return c.orders.DeliveredProduct(ctx, userID, productID)
}

func (c client) DeliveryDate(ctx context.Context, userID, orderID uuid.UUID) (time.Time, error) {
	return c.orders.DeliveryDate(ctx, userID, orderID)
}
