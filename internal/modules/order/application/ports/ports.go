// Package ports declares the order module's inbound (use case) and outbound
// (driven) ports. It depends only on the domain.
package ports

import (
	"context"
	"errors"

	"github.com/billowdev/go-fiber-e-commerce/internal/modules/order/domain"
	"github.com/google/uuid"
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

var ErrNotFound = errors.New("order not found")

// OrderService is the inbound port implemented by the application layer.
type OrderService interface {
	Create(ctx context.Context, in CreateOrderInput) (*domain.Order, error)
	GetByID(ctx context.Context, id uuid.UUID) (*domain.Order, error)
	List(ctx context.Context, limit, offset int) (Page[domain.Order], error)
}

type CreateOrderInput struct {
	TotalPrice float64   `json:"total_price"`
	CreatedBy  uuid.UUID `json:"created_by"`
}

// OrderRepository is the outbound port implemented by persistence adapters.
// Implementations must return ErrNotFound when no row matches.
type OrderRepository interface {
	Create(ctx context.Context, o *domain.Order) error
	FindByID(ctx context.Context, id uuid.UUID) (*domain.Order, error)
	// List returns one page, newest first, plus the total row count.
	List(ctx context.Context, limit, offset int) (Page[domain.Order], error)
}
