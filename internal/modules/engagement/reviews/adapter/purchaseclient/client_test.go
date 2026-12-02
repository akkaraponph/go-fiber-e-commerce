package purchaseclient_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/engagement/reviews/adapter/purchaseclient"
)

type orders struct {
	delivered bool
	date      time.Time
	err       error
}

func (o orders) DeliveredProduct(context.Context, uuid.UUID, uuid.UUID) (bool, error) {
	return o.delivered, o.err
}
func (o orders) DeliveryDate(context.Context, uuid.UUID, uuid.UUID) (time.Time, error) {
	return o.date, o.err
}

func TestClientDelegates(t *testing.T) {
	now := time.Now()
	c := purchaseclient.New(orders{delivered: true, date: now})
	ok, err := c.DeliveredProduct(context.Background(), uuid.New(), uuid.New())
	date, err2 := c.DeliveryDate(context.Background(), uuid.New(), uuid.New())
	if !ok || err != nil || !date.Equal(now) || err2 != nil {
		t.Fatalf("ok=%v date=%v err=%v/%v", ok, date, err, err2)
	}
}

func TestClientKeepsErrorIdentity(t *testing.T) {
	want := errors.New("not delivered")
	c := purchaseclient.New(orders{err: want})
	if _, err := c.DeliveredProduct(context.Background(), uuid.New(), uuid.New()); !errors.Is(err, want) {
		t.Fatalf("err = %v", err)
	}
	if _, err := c.DeliveryDate(context.Background(), uuid.New(), uuid.New()); !errors.Is(err, want) {
		t.Fatalf("err = %v", err)
	}
}
