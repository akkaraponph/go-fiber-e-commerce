package clients_test

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/google/uuid"
	"github.com/refactorroom/go-fiber-e-commerce/internal/adapters/graphql"
	"github.com/refactorroom/go-fiber-e-commerce/internal/adapters/graphql/clients"
	commerce "github.com/refactorroom/go-fiber-e-commerce/internal/application/domain/commerce"
	catalogapi "github.com/refactorroom/go-fiber-e-commerce/internal/modules/storefront/catalog/api"
	orderapi "github.com/refactorroom/go-fiber-e-commerce/internal/modules/storefront/order/api"
)

type listing struct {
	rows []catalogapi.ProductSummary
	err  error
	got  [3]any
}

func (l *listing) Products(_ context.Context, c uuid.UUID, limit, offset int) ([]catalogapi.ProductSummary, error) {
	l.got = [3]any{c, limit, offset}
	return l.rows, l.err
}

type orders struct {
	res    orderapi.CheckoutResult
	err    error
	coupon string
}

func (o *orders) Checkout(_ context.Context, _ uuid.UUID, coupon string) (orderapi.CheckoutResult, error) {
	o.coupon = coupon
	return o.res, o.err
}

func TestProductsMapsRowsAndForwardsArguments(t *testing.T) {
	id, cat := uuid.New(), uuid.New()
	l := &listing{rows: []catalogapi.ProductSummary{{ID: id, Name: "bag", BasePriceMinor: 5}}}
	got, err := clients.Products{Listing: l}.Products(context.Background(), cat, 7, 3)
	if err != nil || len(got) != 1 || got[0] != (graphql.ProductView{ID: id, Name: "bag", BasePriceMinor: 5}) {
		t.Fatalf("got %+v, %v", got, err)
	}
	if l.got != [3]any{cat, 7, 3} {
		t.Fatalf("arguments not forwarded: %v", l.got)
	}
}

func TestProductsPropagatesErrors(t *testing.T) {
	want := errors.New("boom")
	if _, err := (clients.Products{Listing: &listing{err: want}}).Products(context.Background(), uuid.Nil, 1, 0); !errors.Is(err, want) {
		t.Fatalf("err = %v", err)
	}
}

func TestCheckoutTranslatesCartEmptyIncludingWrapped(t *testing.T) {
	for _, err := range []error{orderapi.ErrCartEmpty, fmt.Errorf("wrapped: %w", orderapi.ErrCartEmpty)} {
		_, got := clients.Checkout{Orders: &orders{err: err}}.Checkout(context.Background(), uuid.New(), "")
		if !errors.Is(got, graphql.ErrCartEmpty) {
			t.Fatalf("err = %v, want graphql.ErrCartEmpty", got)
		}
	}
}

func TestCheckoutPassesOtherErrorsAndMapsResult(t *testing.T) {
	_, got := clients.Checkout{Orders: &orders{err: commerce.ErrConflict}}.Checkout(context.Background(), uuid.New(), "")
	if !errors.Is(got, commerce.ErrConflict) || errors.Is(got, graphql.ErrCartEmpty) {
		t.Fatalf("err = %v", got)
	}
	id := uuid.New()
	o := &orders{res: orderapi.CheckoutResult{ID: id, Status: "pending", SubtotalMinor: 10, DiscountMinor: 1, TotalMinor: 9}}
	view, err := clients.Checkout{Orders: o}.Checkout(context.Background(), uuid.New(), "LEARN10")
	if err != nil || o.coupon != "LEARN10" || view != (graphql.CheckoutView{ID: id, Status: "pending", SubtotalMinor: 10, DiscountMinor: 1, TotalMinor: 9}) {
		t.Fatalf("view %+v coupon %q err %v", view, o.coupon, err)
	}
}
