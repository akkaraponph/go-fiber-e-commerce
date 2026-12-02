package application_test

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/storefront/shopping_cart/api"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/storefront/shopping_cart/application"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/storefront/shopping_cart/domain"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/storefront/shopping_cart/port"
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
	return nil, port.ErrNotFound
}
func (f *fakeRepo) AddItem(_ context.Context, it *domain.CartItem) error {
	f.added = append(f.added, it)
	return nil
}
func (f *fakeRepo) CheckoutActive(_ context.Context, u uuid.UUID) (*domain.Cart, error) {
	for _, c := range f.carts {
		if c.UserID == u && c.Status == domain.StatusActive {
			c.Status = domain.StatusCompleted
			return c, nil
		}
	}
	return nil, api.ErrNoActiveCart
}

func newSvc() (port.CartService, *fakeRepo) {
	r := &fakeRepo{carts: map[uuid.UUID]*domain.Cart{}}
	return application.NewCartService(r), r
}

func TestCreate(t *testing.T) {
	svc, _ := newSvc()
	if _, err := svc.Create(context.Background(), uuid.Nil); !errors.Is(err, application.ErrInvalidInput) {
		t.Fatalf("nil user: err = %v", err)
	}
	c, err := svc.Create(context.Background(), uuid.New())
	if err != nil || c.Status != domain.StatusActive {
		t.Fatalf("got %+v, %v", c, err)
	}
}

func TestOwnership(t *testing.T) {
	svc, repo := newSvc()
	owner, other := uuid.New(), uuid.New()
	cart, _ := svc.Create(context.Background(), owner)
	if _, err := svc.GetByID(context.Background(), other, cart.ID); !errors.Is(err, port.ErrNotFound) {
		t.Errorf("get by other: %v", err)
	}
	in := port.AddItemInput{ProductID: uuid.New(), Quantity: 1}
	if _, err := svc.AddItem(context.Background(), other, cart.ID, in); !errors.Is(err, port.ErrNotFound) || len(repo.added) != 0 {
		t.Errorf("add by other: err=%v added=%d", err, len(repo.added))
	}
	if _, err := svc.GetByID(context.Background(), owner, cart.ID); err != nil {
		t.Errorf("get by owner: %v", err)
	}
}

func TestAddItem(t *testing.T) {
	svc, repo := newSvc()
	user := uuid.New()
	cart, _ := svc.Create(context.Background(), user)
	p := uuid.New()
	tests := []struct {
		name    string
		cartID  uuid.UUID
		in      port.AddItemInput
		wantErr error
	}{
		{"ok", cart.ID, port.AddItemInput{ProductID: p, Quantity: 2, UnitPriceMinor: 500}, nil},
		{"zero qty", cart.ID, port.AddItemInput{ProductID: p, Quantity: 0}, application.ErrInvalidInput},
		{"negative qty", cart.ID, port.AddItemInput{ProductID: p, Quantity: -1}, application.ErrInvalidInput},
		{"nil product", cart.ID, port.AddItemInput{Quantity: 1}, application.ErrInvalidInput},
		{"negative price", cart.ID, port.AddItemInput{ProductID: p, Quantity: 1, UnitPriceMinor: -1}, application.ErrInvalidInput},
		{"missing cart", uuid.New(), port.AddItemInput{ProductID: p, Quantity: 1}, port.ErrNotFound},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			before := len(repo.added)
			_, err := svc.AddItem(context.Background(), user, tt.cartID, tt.in)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("err = %v, want %v", err, tt.wantErr)
			}
			if tt.wantErr != nil && len(repo.added) != before {
				t.Fatal("rejected input must not reach the repository")
			}
		})
	}
}

func TestCheckoutActive(t *testing.T) {
	svc, repo := newSvc()
	user := uuid.New()
	if _, err := svc.CheckoutActive(context.Background(), user); !errors.Is(err, api.ErrNoActiveCart) {
		t.Fatalf("err = %v", err)
	}
	c, _ := svc.Create(context.Background(), user)
	p := uuid.New()
	repo.carts[c.ID].Items = []domain.CartItem{{ProductID: p, Quantity: 3, UnitPriceMinor: 70}}
	snap, err := svc.CheckoutActive(context.Background(), user)
	if err != nil || snap.CartID != c.ID || len(snap.Lines) != 1 || snap.Lines[0].UnitPriceMinor != 70 || snap.Lines[0].Quantity != 3 {
		t.Fatalf("snap=%+v err=%v", snap, err)
	}
}
