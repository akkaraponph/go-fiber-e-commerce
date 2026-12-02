package catalogclient_test

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/storefront/order/adapter/catalogclient"
)

type provider struct {
	calls []string
	err   error
}

func (p *provider) Price(context.Context, uuid.UUID, uuid.UUID) (int64, error) {
	p.calls = append(p.calls, "price")
	return 42, p.err
}
func (p *provider) Reserve(context.Context, uuid.UUID, int) error {
	p.calls = append(p.calls, "reserve")
	return p.err
}
func (p *provider) Release(context.Context, uuid.UUID, int) error {
	p.calls = append(p.calls, "release")
	return p.err
}

func TestClientDelegatesAndKeepsErrorIdentity(t *testing.T) {
	want := errors.New("provider failure")
	p := &provider{err: want}
	c := catalogclient.New(p)
	price, err := c.Price(context.Background(), uuid.New(), uuid.New())
	if price != 42 || !errors.Is(err, want) {
		t.Fatalf("price %d err %v", price, err)
	}
	if !errors.Is(c.Reserve(context.Background(), uuid.New(), 1), want) || !errors.Is(c.Release(context.Background(), uuid.New(), 1), want) {
		t.Fatal("stock errors lost identity")
	}
	if len(p.calls) != 3 {
		t.Fatalf("calls = %v", p.calls)
	}
}
