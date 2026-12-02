// Package ports declares the order module's inbound (use case) and outbound
// (driven) ports. It depends only on the domain.
package ports

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/order/domain"
)

// Page is one page of results. The generic GORM-based helper in
// pkg/helpers/pagination cannot be used from the application layer without
// importing GORM, so the module owns this small type.
type Page[T any] struct {
	Items  []T   `json:"rows"`
	Total  int64 `json:"total"`
	Limit  int   `json:"limit"`
	Offset int   `json:"offset"`
}

var (
	ErrNotFound     = errors.New("order not found")
	ErrConflict     = errors.New("order was modified concurrently")
	ErrEmptyCart    = errors.New("cart has no items")
	ErrNoActiveCart = errors.New("no active cart")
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

// CreateOrderInput creates an order without a cart. TotalAmount is in minor units.
type CreateOrderInput struct {
	TotalAmount int64          `json:"total_amount"`
	Items       []PurchaseLine `json:"items"`
	CheckoutOptions
}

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

// CartLine is one line of a checked-out cart. Money is in minor units.
type CartLine struct {
	ProductID      uuid.UUID
	VariantID      uuid.UUID
	Quantity       int
	UnitPriceMinor int64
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
