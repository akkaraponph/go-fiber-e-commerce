package port

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/engagement/reviews/domain"
)

type Repository interface {
	Insert(context.Context, domain.Kind, domain.Review) (domain.Review, error)
	Product(context.Context, uuid.UUID, int, int) ([]domain.Review, error)
	Shipping(context.Context, uuid.UUID, uuid.UUID) (domain.Review, error)
	Pending(context.Context, domain.Kind, int, int) ([]domain.Review, error)
	Moderate(context.Context, domain.Kind, uuid.UUID, string) (domain.Review, error)
}

// Purchases is what reviews need to know about fulfilled orders. Implemented by an adapter over another module.
type Purchases interface {
	DeliveredProduct(ctx context.Context, userID, productID uuid.UUID) (bool, error)
	DeliveryDate(ctx context.Context, userID, orderID uuid.UUID) (time.Time, error)
}
