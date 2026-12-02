package port

import (
	"context"

	"github.com/google/uuid"
	"github.com/refactorroom/go-fiber-e-commerce/internal/application/domain/commerce"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/storefront/order/api"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/storefront/order/domain"
)

// OrderService is the inbound port. Every method acts for actor and reports
// ErrNotFound for orders the actor does not own.
type OrderService interface {
	Create(ctx context.Context, actor uuid.UUID, in CreateOrderInput) (*domain.Order, error)
	GetByID(ctx context.Context, actor, id uuid.UUID) (*domain.Order, error)
	List(ctx context.Context, actor uuid.UUID, limit, offset int) (Page[domain.Order], error)
	// Cancel moves a pending order to cancelled (domain.ErrInvalidTransition otherwise).
	Cancel(ctx context.Context, actor, id uuid.UUID) (*domain.Order, error)
	// Checkout turns the actor's active cart into an order, atomically.
	Checkout(ctx context.Context, actor uuid.UUID) (*domain.Order, error)
}

type Storefront interface {
	OrderService
	api.Purchases
	CheckoutWithDetails(ctx context.Context, owner uuid.UUID, in CheckoutOptions) (*domain.Order, error)
	Pay(ctx context.Context, owner, id uuid.UUID, method string) (domain.Payment, error)
	Ship(ctx context.Context, actor commerce.Actor, id uuid.UUID, in Fulfillment) (*domain.Order, error)
	Deliver(ctx context.Context, actor commerce.Actor, id uuid.UUID) (*domain.Order, error)
	StaffOrders(ctx context.Context, actor commerce.Actor, status domain.Status, limit, offset int) (Page[domain.Order], error)
	Details(ctx context.Context, actor commerce.Actor, id uuid.UUID) (domain.Details, error)
}
