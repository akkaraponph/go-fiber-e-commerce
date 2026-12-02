package service_test

import (
	"context"
	"errors"
	"testing"

	"github.com/billowdev/go-fiber-e-commerce/internal/modules/order/application/ports"
	"github.com/billowdev/go-fiber-e-commerce/internal/modules/order/application/service"
	"github.com/billowdev/go-fiber-e-commerce/internal/modules/order/domain"
	"github.com/google/uuid"
)

type fakeRepo struct {
	byID        map[uuid.UUID]*domain.Order
	lastLimit   int
	lastOffset  int
	createCalls int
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
		return o, nil
	}
	return nil, ports.ErrNotFound
}
func (f *fakeRepo) List(_ context.Context, limit, offset int) (ports.Page[domain.Order], error) {
	f.lastLimit, f.lastOffset = limit, offset
	return ports.Page[domain.Order]{Total: int64(len(f.byID))}, nil
}

func TestCreate(t *testing.T) {
	user := uuid.New()
	tests := []struct {
		name    string
		in      ports.CreateOrderInput
		wantErr error
	}{
		{"ok", ports.CreateOrderInput{TotalPrice: 10, CreatedBy: user}, nil},
		{"zero total ok", ports.CreateOrderInput{TotalPrice: 0, CreatedBy: user}, nil},
		{"negative total", ports.CreateOrderInput{TotalPrice: -1, CreatedBy: user}, service.ErrInvalidInput},
		{"nil creator", ports.CreateOrderInput{TotalPrice: 1}, service.ErrInvalidInput},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := newFake()
			o, err := service.NewOrderService(repo).Create(context.Background(), tt.in)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("err = %v, want %v", err, tt.wantErr)
			}
			if tt.wantErr != nil {
				if repo.createCalls != 0 {
					t.Fatal("repository must not be called on invalid input")
				}
				return
			}
			if o.Status != service.StatusPending || o.ID == uuid.Nil {
				t.Fatalf("got status=%q id=%v", o.Status, o.ID)
			}
		})
	}
}

func TestGetByIDNotFound(t *testing.T) {
	_, err := service.NewOrderService(newFake()).GetByID(context.Background(), uuid.New())
	if !errors.Is(err, ports.ErrNotFound) {
		t.Fatalf("err = %v", err)
	}
}

func TestListClampsPaging(t *testing.T) {
	tests := []struct{ limit, offset, wantLimit, wantOffset int }{
		{0, 0, 20, 0}, {-5, -1, 20, 0}, {101, 3, 20, 3}, {100, 7, 100, 7}, {1, 0, 1, 0},
	}
	for _, tt := range tests {
		repo := newFake()
		page, err := service.NewOrderService(repo).List(context.Background(), tt.limit, tt.offset)
		if err != nil {
			t.Fatal(err)
		}
		if repo.lastLimit != tt.wantLimit || repo.lastOffset != tt.wantOffset || page.Limit != tt.wantLimit || page.Offset != tt.wantOffset {
			t.Errorf("in(%d,%d): repo(%d,%d) page(%d,%d) want (%d,%d)", tt.limit, tt.offset,
				repo.lastLimit, repo.lastOffset, page.Limit, page.Offset, tt.wantLimit, tt.wantOffset)
		}
	}
}
