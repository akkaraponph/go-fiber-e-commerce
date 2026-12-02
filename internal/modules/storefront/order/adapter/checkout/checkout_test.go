package checkout_test

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	commerce "github.com/refactorroom/go-fiber-e-commerce/internal/application/domain/commerce"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/storefront/order/adapter/checkout"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/storefront/order/api"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/storefront/order/domain"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/storefront/order/port"
)

type source struct {
	order *domain.Order
	err   error
	opts  port.CheckoutOptions
}

func (s *source) CheckoutWithDetails(_ context.Context, _ uuid.UUID, in port.CheckoutOptions) (*domain.Order, error) {
	s.opts = in
	return s.order, s.err
}

func TestCheckoutMapsOrderAndSendsOnlyCoupon(t *testing.T) {
	id := uuid.New()
	s := &source{order: &domain.Order{ID: id, Status: domain.StatusPending, SubtotalMinor: 10, DiscountMinor: 1, TotalAmount: 9}}
	got, err := checkout.New(s).Checkout(context.Background(), uuid.New(), "LEARN10")
	if err != nil || got != (api.CheckoutResult{ID: id, Status: "pending", SubtotalMinor: 10, DiscountMinor: 1, TotalMinor: 9}) {
		t.Fatalf("got %+v, %v", got, err)
	}
	if s.opts.CouponCode != "LEARN10" || s.opts.Billing != nil || s.opts.Shipping != nil {
		t.Fatalf("options = %+v", s.opts)
	}
}

func TestCheckoutTranslatesErrors(t *testing.T) {
	other := errors.New("private SQL detail")
	for _, tc := range []struct {
		name string
		in   error
		is   error
	}{
		{"no cart", port.ErrNoActiveCart, api.ErrCartEmpty},
		{"empty cart", port.ErrEmptyCart, api.ErrCartEmpty},
		{"invalid line", domain.ErrInvalidLine, commerce.ErrInvalid},
		{"missing", commerce.ErrMissing, commerce.ErrMissing},
		{"other", other, other},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := checkout.New(&source{err: tc.in}).Checkout(context.Background(), uuid.New(), "")
			if !errors.Is(err, tc.is) {
				t.Fatalf("err = %v, want %v", err, tc.is)
			}
		})
	}
}
