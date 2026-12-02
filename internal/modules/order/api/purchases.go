package api

import (
	"context"
	"time"

	"github.com/google/uuid"
)

// Purchases is the review module's view of fulfilled orders.
type Purchases interface {
	DeliveredProduct(ctx context.Context, userID, productID uuid.UUID) (bool, error)
	DeliveryDate(ctx context.Context, userID, orderID uuid.UUID) (time.Time, error)
}
