package application_test

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/storefront/order/application"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/storefront/order/domain"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/storefront/order/port"
)

type fakeRepo struct {
	byID        map[uuid.UUID]*domain.Order
	lastLimit   int
	lastOffset  int
	lastOwner   uuid.UUID
	createCalls int
	updateErr   error
}

func newFake() *fakeRepo { return &fakeRepo{byID: map[uuid.UUID]*domain.Order{}} }

func (f *fakeRepo) Create(_ context.Context, o *domain.Order) error {
	f.createCalls++
	o.ID = uuid.New()
	f.byID[o.ID] = o
	return nil
}
func (f *fakeRepo) FindByID(_ context.Context, id uuid.UUID) (*domain.Order, error) {
	if o, ok := f.byID[id]; ok {
		c := *o
		return &c, nil
	}
	return nil, port.ErrNotFound
}
func (f *fakeRepo) List(_ context.Context, owner uuid.UUID, limit, offset int) (port.Page[domain.Order], error) {
	f.lastOwner, f.lastLimit, f.lastOffset = owner, limit, offset
	return port.Page[domain.Order]{}, nil
}
func (f *fakeRepo) UpdateStatus(_ context.Context, id uuid.UUID, from, to domain.Status) error {
	if f.updateErr != nil {
		return f.updateErr
	}
	f.byID[id].Status = to
	return nil
}

type fakeCarts struct {
	lines []port.CartLine
	err   error
	calls int
}

func (f *fakeCarts) CheckoutActiveCart(context.Context, uuid.UUID) ([]port.CartLine, error) {
	f.calls++
	return f.lines, f.err
}

// fakeTx records whether fn failed, standing in for rollback.
type fakeTx struct{ rolledBack bool }

func (f *fakeTx) WithinTransaction(ctx context.Context, fn func(context.Context) error) error {
	err := fn(ctx)
	f.rolledBack = err != nil
	return err
}

func svc(repo *fakeRepo, carts *fakeCarts, tx *fakeTx) port.OrderService {
	return application.NewOrderService(repo, carts, tx)
}

func TestCreate(t *testing.T) {
	user := uuid.New()
	tests := []struct {
		name    string
		actor   uuid.UUID
		in      port.CreateOrderInput
		wantErr error
	}{
		{"ok", user, port.CreateOrderInput{TotalAmount: 10}, nil},
		{"zero ok", user, port.CreateOrderInput{}, nil},
		{"negative total", user, port.CreateOrderInput{TotalAmount: -1}, application.ErrInvalidInput},
		{"nil actor", uuid.Nil, port.CreateOrderInput{TotalAmount: 1}, application.ErrInvalidInput},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := newFake()
			o, err := svc(repo, &fakeCarts{}, &fakeTx{}).Create(context.Background(), tt.actor, tt.in)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("err = %v, want %v", err, tt.wantErr)
			}
			if tt.wantErr != nil {
				if repo.createCalls != 0 {
					t.Fatal("repository must not be called on invalid input")
				}
				return
			}
			if o.Status != domain.StatusPending || o.CreatedBy != tt.actor {
				t.Fatalf("got status=%q owner=%v", o.Status, o.CreatedBy)
			}
		})
	}
}

func TestOwnershipHidesOtherUsersOrders(t *testing.T) {
	repo := newFake()
	owner, other := uuid.New(), uuid.New()
	s := svc(repo, &fakeCarts{}, &fakeTx{})
	o, _ := s.Create(context.Background(), owner, port.CreateOrderInput{TotalAmount: 1})
	if _, err := s.GetByID(context.Background(), other, o.ID); !errors.Is(err, port.ErrNotFound) {
		t.Errorf("get by other user: %v", err)
	}
	if _, err := s.Cancel(context.Background(), other, o.ID); !errors.Is(err, port.ErrNotFound) {
		t.Errorf("cancel by other user: %v", err)
	}
	if repo.byID[o.ID].Status != domain.StatusPending {
		t.Error("other user's cancel must not change the order")
	}
	if _, err := s.GetByID(context.Background(), owner, o.ID); err != nil {
		t.Errorf("owner get: %v", err)
	}
}

func TestCancel(t *testing.T) {
	user := uuid.New()
	for _, tt := range []struct {
		from    domain.Status
		updErr  error
		wantErr error
	}{
		{domain.StatusPending, nil, nil},
		{domain.StatusPaid, nil, domain.ErrInvalidTransition},
		{domain.StatusCancelled, nil, domain.ErrInvalidTransition},
		{domain.StatusPending, port.ErrConflict, port.ErrConflict},
	} {
		repo := newFake()
		id := uuid.New()
		repo.byID[id] = &domain.Order{ID: id, CreatedBy: user, Status: tt.from}
		repo.updateErr = tt.updErr
		o, err := svc(repo, &fakeCarts{}, &fakeTx{}).Cancel(context.Background(), user, id)
		if !errors.Is(err, tt.wantErr) {
			t.Errorf("%s: err = %v, want %v", tt.from, err, tt.wantErr)
		}
		if tt.wantErr == nil && o.Status != domain.StatusCancelled {
			t.Errorf("%s: status = %s", tt.from, o.Status)
		}
	}
}

func TestCheckout(t *testing.T) {
	user := uuid.New()
	p := uuid.New()
	t.Run("builds order from cart lines", func(t *testing.T) {
		repo, tx := newFake(), &fakeTx{}
		carts := &fakeCarts{lines: []port.CartLine{{ProductID: p, Quantity: 2, UnitPriceMinor: 100}, {ProductID: p, Quantity: 3, UnitPriceMinor: 50}}}
		o, err := svc(repo, carts, tx).Checkout(context.Background(), user)
		if err != nil {
			t.Fatal(err)
		}
		if o.TotalAmount != 350 || len(o.Items) != 2 || o.CreatedBy != user || tx.rolledBack {
			t.Fatalf("got %+v rolledBack=%v", o, tx.rolledBack)
		}
	})
	t.Run("empty cart rolls back and creates nothing", func(t *testing.T) {
		repo, tx := newFake(), &fakeTx{}
		_, err := svc(repo, &fakeCarts{}, tx).Checkout(context.Background(), user)
		if !errors.Is(err, port.ErrEmptyCart) || !tx.rolledBack || repo.createCalls != 0 {
			t.Fatalf("err=%v rolledBack=%v creates=%d", err, tx.rolledBack, repo.createCalls)
		}
	})
	t.Run("no active cart", func(t *testing.T) {
		repo := newFake()
		_, err := svc(repo, &fakeCarts{err: port.ErrNoActiveCart}, &fakeTx{}).Checkout(context.Background(), user)
		if !errors.Is(err, port.ErrNoActiveCart) || repo.createCalls != 0 {
			t.Fatalf("err=%v", err)
		}
	})
	t.Run("invalid line rolls back", func(t *testing.T) {
		repo, tx := newFake(), &fakeTx{}
		_, err := svc(repo, &fakeCarts{lines: []port.CartLine{{ProductID: p, Quantity: 0, UnitPriceMinor: 1}}}, tx).Checkout(context.Background(), user)
		if !errors.Is(err, domain.ErrInvalidLine) || !tx.rolledBack || repo.createCalls != 0 {
			t.Fatalf("err=%v", err)
		}
	})
	t.Run("nil actor", func(t *testing.T) {
		carts := &fakeCarts{}
		_, err := svc(newFake(), carts, &fakeTx{}).Checkout(context.Background(), uuid.Nil)
		if !errors.Is(err, application.ErrInvalidInput) || carts.calls != 0 {
			t.Fatalf("err=%v", err)
		}
	})
}

func TestListClampsPagingAndScopesToActor(t *testing.T) {
	tests := []struct{ limit, offset, wantLimit, wantOffset int }{
		{0, 0, 20, 0}, {-5, -1, 20, 0}, {101, 3, 20, 3}, {100, 7, 100, 7}, {1, 0, 1, 0},
	}
	actor := uuid.New()
	for _, tt := range tests {
		repo := newFake()
		page, err := svc(repo, &fakeCarts{}, &fakeTx{}).List(context.Background(), actor, tt.limit, tt.offset)
		if err != nil {
			t.Fatal(err)
		}
		if repo.lastOwner != actor || repo.lastLimit != tt.wantLimit || repo.lastOffset != tt.wantOffset ||
			page.Limit != tt.wantLimit || page.Offset != tt.wantOffset {
			t.Errorf("in(%d,%d): repo(%v,%d,%d) page(%d,%d)", tt.limit, tt.offset,
				repo.lastOwner, repo.lastLimit, repo.lastOffset, page.Limit, page.Offset)
		}
	}
}
