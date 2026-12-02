package graphql

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/refactorroom/go-fiber-e-commerce/internal/core/commerce"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/catalog/domain"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/order/application/ports"
	order "github.com/refactorroom/go-fiber-e-commerce/internal/modules/order/domain"
	"github.com/vektah/gqlparser/v2/gqlerror"
)

// ProductReader is the application capability needed by the GraphQL adapter.
type ProductReader interface {
	Products(context.Context, uuid.UUID, int, int) ([]domain.Product, error)
}

// CartCheckout is the order application capability needed by the mutation.
type CartCheckout interface {
	CheckoutWithDetails(context.Context, uuid.UUID, ports.CheckoutOptions) (*order.Order, error)
}

type checkoutOwnerKey struct{}

type Resolver struct {
	ProductsReader ProductReader
	Orders         CartCheckout
}

func inputError(message string) error {
	return graphQLError("BAD_USER_INPUT", message)
}

func checkoutError(err error) error {
	switch {
	case errors.Is(err, ports.ErrNoActiveCart), errors.Is(err, ports.ErrEmptyCart):
		return graphQLError("CART_EMPTY", "no items in the active cart")
	case errors.Is(err, commerce.ErrInvalid), errors.Is(err, order.ErrInvalidLine):
		return inputError("invalid checkout")
	case errors.Is(err, commerce.ErrMissing):
		return graphQLError("NOT_FOUND", "a checkout item is unavailable")
	case errors.Is(err, commerce.ErrConflict):
		return graphQLError("CONFLICT", "checkout conflicts with current store state")
	default:
		return graphQLError("INTERNAL", "internal server error")
	}
}

func graphQLError(code, message string) error {
	return &gqlerror.Error{Message: message, Extensions: map[string]any{"code": code}}
}
