package service_test

import (
	"context"
	"errors"
	"testing"

	"github.com/billowdev/go-fiber-e-commerce/internal/modules/shopping_cart/application/ports"
	"github.com/billowdev/go-fiber-e-commerce/internal/modules/shopping_cart/application/service"
	"github.com/billowdev/go-fiber-e-commerce/internal/modules/shopping_cart/domain"
	"github.com/google/uuid"
)

type fakeRepo struct {
	carts map[uuid.UUID]*domain.Cart
	added []*domain.CartItem
}

func (f *fakeRepo) Create(_ context.Context, c *domain.Cart) error {
	c.ID = uuid.New()
	f.carts[c.ID] = c
	return nil
}
func (f *fakeRepo) FindByID(_ context.Context, id uuid.UUID) (*domain.Cart, error) {
	if c, ok := f.carts[id]; ok {
		return c, nil
	}
	return nil, ports.ErrNotFound
}
func (f *fakeRepo) AddItem(_ context.Context, it *domain.CartItem) error {
	if _, ok := f.carts[it.CartID]; !ok {
		return ports.ErrNotFound
	}
	f.added = append(f.added, it)
	return nil
}

func newSvc() (ports.CartService, *fakeRepo) {
	r := &fakeRepo{carts: map[uuid.UUID]*domain.Cart{}}
	return service.NewCartService(r), r
}

func TestCreate(t *testing.T) {
	svc, _ := newSvc()
	if _, err := svc.Create(context.Background(), uuid.Nil); !errors.Is(err, service.ErrInvalidInput) {
		t.Fatalf("nil user: err = %v", err)
	}
	c, err := svc.Create(context.Background(), uuid.New())
	if err != nil || c.Status != service.StatusActive {
		t.Fatalf("got %+v, %v", c, err)
	}
}

func TestAddItem(t *testing.T) {
	svc, repo := newSvc()
	cart, _ := svc.Create(context.Background(), uuid.New())
	p := uuid.New()
	tests := []struct {
		name    string
		cartID  uuid.UUID
		in      ports.AddItemInput
		wantErr error
	}{
		{"ok", cart.ID, ports.AddItemInput{ProductID: p, Quantity: 2, UnitPrice: 5}, nil},
		{"zero qty", cart.ID, ports.AddItemInput{ProductID: p, Quantity: 0, UnitPrice: 5}, service.ErrInvalidInput},
		{"negative qty", cart.ID, ports.AddItemInput{ProductID: p, Quantity: -1, UnitPrice: 5}, service.ErrInvalidInput},
		{"nil product", cart.ID, ports.AddItemInput{Quantity: 1, UnitPrice: 5}, service.ErrInvalidInput},
		{"negative price", cart.ID, ports.AddItemInput{ProductID: p, Quantity: 1, UnitPrice: -1}, service.ErrInvalidInput},
		{"missing cart", uuid.New(), ports.AddItemInput{ProductID: p, Quantity: 1, UnitPrice: 1}, ports.ErrNotFound},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			before := len(repo.added)
			_, err := svc.AddItem(context.Background(), tt.cartID, tt.in)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("err = %v, want %v", err, tt.wantErr)
			}
			if tt.wantErr == service.ErrInvalidInput && len(repo.added) != before {
				t.Fatal("invalid input must not reach the repository")
			}
		})
	}
}
