package domain_test

import (
	"errors"
	"math"
	"testing"

	"github.com/google/uuid"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/storefront/order/domain"
)

func TestTransitionTable(t *testing.T) {
	all := []domain.Status{domain.StatusPending, domain.StatusPaid, domain.StatusShipped, domain.StatusDelivered, domain.StatusCancelled, "bogus"}
	allowed := map[[2]domain.Status]bool{
		{domain.StatusPending, domain.StatusPaid}:      true,
		{domain.StatusPending, domain.StatusCancelled}: true,
		{domain.StatusPaid, domain.StatusShipped}:      true,
		{domain.StatusShipped, domain.StatusDelivered}: true,
	}
	for _, from := range all {
		for _, to := range all {
			o := &domain.Order{Status: from}
			err := o.Transition(to)
			if allowed[[2]domain.Status{from, to}] {
				if err != nil || o.Status != to {
					t.Errorf("%s->%s: err=%v status=%s, want allowed", from, to, err, o.Status)
				}
			} else if !errors.Is(err, domain.ErrInvalidTransition) || o.Status != from {
				t.Errorf("%s->%s: err=%v status=%s, want rejected and unchanged", from, to, err, o.Status)
			}
		}
	}
}

func TestNewOrder(t *testing.T) {
	u, p := uuid.New(), uuid.New()
	o, err := domain.NewOrder(u, []domain.Line{{ProductID: p, Quantity: 2, UnitPriceMinor: 150}, {ProductID: p, Quantity: 1, UnitPriceMinor: 5}})
	if err != nil {
		t.Fatal(err)
	}
	if o.TotalAmount != 305 || o.Status != domain.StatusPending || o.Items[0].TotalMinor != 300 {
		t.Fatalf("got total=%d status=%s item0=%d", o.TotalAmount, o.Status, o.Items[0].TotalMinor)
	}
	if o.Items[0].UnitPriceMinor != 150 {
		t.Fatal("unit price must be snapshotted on the item")
	}

	bad := map[string][]domain.Line{
		"empty":          nil,
		"zero qty":       {{ProductID: p, Quantity: 0, UnitPriceMinor: 1}},
		"negative qty":   {{ProductID: p, Quantity: -1, UnitPriceMinor: 1}},
		"negative price": {{ProductID: p, Quantity: 1, UnitPriceMinor: -1}},
		"nil product":    {{ProductID: uuid.Nil, Quantity: 1, UnitPriceMinor: 1}},
		"line overflow":  {{ProductID: p, Quantity: 2, UnitPriceMinor: math.MaxInt64}},
		"sum overflow":   {{ProductID: p, Quantity: 1, UnitPriceMinor: math.MaxInt64}, {ProductID: p, Quantity: 1, UnitPriceMinor: 1}},
	}
	for name, lines := range bad {
		if _, err := domain.NewOrder(u, lines); !errors.Is(err, domain.ErrInvalidLine) {
			t.Errorf("%s: err = %v", name, err)
		}
	}
	if _, err := domain.NewOrder(uuid.Nil, []domain.Line{{ProductID: p, Quantity: 1, UnitPriceMinor: 1}}); !errors.Is(err, domain.ErrInvalidLine) {
		t.Errorf("nil owner: err = %v", err)
	}
	if o, err := domain.NewOrder(u, []domain.Line{{ProductID: p, Quantity: 1, UnitPriceMinor: 0}}); err != nil || o.TotalAmount != 0 {
		t.Errorf("free item should be allowed: %v", err)
	}
}
