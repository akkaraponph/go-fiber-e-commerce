package port

import (
	"context"

	"github.com/google/uuid"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/storefront/order/api"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/storefront/order/domain"
)

// OrderRepository is the outbound port. It must join a transaction carried by ctx.
type OrderRepository interface {
	// Create stores the order and its items; on return o holds generated ids.
	Create(ctx context.Context, o *domain.Order) error
	// FindByID returns the order with items, or ErrNotFound.
	FindByID(ctx context.Context, id uuid.UUID) (*domain.Order, error)
	// List returns one owner's orders, newest first, plus that owner's total.
	List(ctx context.Context, owner uuid.UUID, limit, offset int) (Page[domain.Order], error)
	// UpdateStatus sets the status only if it is currently from; otherwise ErrConflict.
	UpdateStatus(ctx context.Context, id uuid.UUID, from, to domain.Status) error
}

// CartReader is the outbound port to the shopping-cart module.
type CartReader interface {
	// CheckoutActiveCart completes the owner's active cart and returns its
	// lines, or ErrNoActiveCart. It must join a transaction carried by ctx.
	CheckoutActiveCart(ctx context.Context, owner uuid.UUID) ([]CartLine, error)
}

// Transactor runs fn in one database transaction; ctx given to fn carries it.
type Transactor interface {
	WithinTransaction(ctx context.Context, fn func(ctx context.Context) error) error
}

type OrderDetailsRepository interface {
	api.Purchases
	StaffOrders(context.Context, domain.Status, int, int) (Page[domain.Order], error)
	Lock(context.Context, uuid.UUID) error
	SaveBilling(context.Context, domain.BillingInfo) error
	SaveShipping(context.Context, domain.ShippingInfo) error
	SavePayment(context.Context, domain.Payment) (domain.Payment, error)
	Payment(context.Context, uuid.UUID) (domain.Payment, error)
	Details(context.Context, uuid.UUID) (domain.Details, error)
	MarkShipped(context.Context, uuid.UUID, Fulfillment) error
	MarkDelivered(context.Context, uuid.UUID) error
}

type PaymentGateway interface {
	Charge(ctx context.Context, orderID uuid.UUID, amount int64, method string) (reference string, err error)
}

// Pricing is what checkout needs to price a line. Implemented by an adapter over another module.
type Pricing interface {
	Price(ctx context.Context, productID, variantID uuid.UUID) (int64, error)
}

// Stock reserves and releases inventory. Calls join the transaction carried by ctx.
type Stock interface {
	Reserve(ctx context.Context, productID uuid.UUID, quantity int) error
	Release(ctx context.Context, productID uuid.UUID, quantity int) error
}

// Catalog is the product capability the storefront consumes.
type Catalog interface {
	Pricing
	Stock
}

// Coupons quotes and records discounts. Calls join the transaction carried by ctx.
type Coupons interface {
	Quote(ctx context.Context, code string, subtotal int64) (couponID uuid.UUID, discount int64, err error)
	Apply(ctx context.Context, orderID, couponID uuid.UUID, discount int64) error
	Cancel(ctx context.Context, orderID uuid.UUID) error
}
