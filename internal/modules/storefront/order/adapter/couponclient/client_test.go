package couponclient_test

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/storefront/order/adapter/couponclient"
)

type provider struct {
	code     string
	subtotal int64
	id       uuid.UUID
	err      error
}

func (p *provider) Quote(_ context.Context, code string, subtotal int64) (uuid.UUID, int64, error) {
	p.code, p.subtotal = code, subtotal
	return p.id, 7, p.err
}
func (p *provider) Apply(context.Context, uuid.UUID, uuid.UUID, int64) error { return p.err }
func (p *provider) Cancel(context.Context, uuid.UUID) error                  { return p.err }

func TestClientForwardsArgumentsAndErrors(t *testing.T) {
	want := errors.New("invalid coupon")
	p := &provider{id: uuid.New(), err: want}
	c := couponclient.New(p)
	id, discount, err := c.Quote(context.Background(), "LEARN10", 100)
	if id != p.id || discount != 7 || p.code != "LEARN10" || p.subtotal != 100 || !errors.Is(err, want) {
		t.Fatalf("quote id=%v discount=%d code=%q subtotal=%d err=%v", id, discount, p.code, p.subtotal, err)
	}
	if !errors.Is(c.Apply(context.Background(), uuid.New(), uuid.New(), 1), want) || !errors.Is(c.Cancel(context.Background(), uuid.New()), want) {
		t.Fatal("apply/cancel errors lost identity")
	}
}
