package graphql

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/refactorroom/go-fiber-e-commerce/internal/application/domain/commerce"
	"github.com/vektah/gqlparser/v2/gqlerror"
)

// ErrCartEmpty is returned by a CartCheckout when the buyer has nothing to check out.
var ErrCartEmpty = errors.New("cart empty")

// ProductView is a product as the GraphQL adapter shows it.
type ProductView struct {
	ID             uuid.UUID
	Name           string
	BasePriceMinor int64
}

// CheckoutView is a placed order as the GraphQL adapter shows it. Amounts are minor units.
type CheckoutView struct {
	ID            uuid.UUID
	Status        string
	SubtotalMinor int64
	DiscountMinor int64
	TotalMinor    int64
}

// ProductReader is the capability the products query needs. A nil category (uuid.Nil) means all.
type ProductReader interface {
	Products(ctx context.Context, category uuid.UUID, limit, offset int) ([]ProductView, error)
}

// CartCheckout is the capability the checkout mutation needs. An empty couponCode means no coupon.
type CartCheckout interface {
	Checkout(ctx context.Context, owner uuid.UUID, couponCode string) (CheckoutView, error)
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
	case errors.Is(err, ErrCartEmpty):
		return graphQLError("CART_EMPTY", "no items in the active cart")
	case errors.Is(err, commerce.ErrInvalid):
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
