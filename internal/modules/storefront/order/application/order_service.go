package application

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/storefront/order/domain"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/storefront/order/port"
)

var ErrInvalidInput = errors.New("invalid order input")

type orderService struct {
	repo  port.OrderRepository
	carts port.CartReader
	tx    port.Transactor
}

func NewOrderService(repo port.OrderRepository, carts port.CartReader, tx port.Transactor) port.OrderService {
	return &orderService{repo: repo, carts: carts, tx: tx}
}

func (s *orderService) Create(ctx context.Context, actor uuid.UUID, in port.CreateOrderInput) (*domain.Order, error) {
	if in.TotalAmount < 0 || actor == uuid.Nil {
		return nil, ErrInvalidInput
	}
	o := &domain.Order{TotalAmount: in.TotalAmount, Status: domain.StatusPending, CreatedBy: actor}
	if err := s.repo.Create(ctx, o); err != nil {
		return nil, err
	}
	return o, nil
}

// owned loads an order and hides orders that belong to someone else.
func (s *orderService) owned(ctx context.Context, actor, id uuid.UUID) (*domain.Order, error) {
	o, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if o.CreatedBy != actor {
		return nil, port.ErrNotFound
	}
	return o, nil
}

func (s *orderService) GetByID(ctx context.Context, actor, id uuid.UUID) (*domain.Order, error) {
	return s.owned(ctx, actor, id)
}

func (s *orderService) List(ctx context.Context, actor uuid.UUID, limit, offset int) (port.Page[domain.Order], error) {
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	if offset < 0 {
		offset = 0
	}
	page, err := s.repo.List(ctx, actor, limit, offset)
	if err != nil {
		return port.Page[domain.Order]{}, err
	}
	page.Limit, page.Offset = limit, offset
	return page, nil
}

func (s *orderService) Cancel(ctx context.Context, actor, id uuid.UUID) (*domain.Order, error) {
	o, err := s.owned(ctx, actor, id)
	if err != nil {
		return nil, err
	}
	from := o.Status
	if err := o.Transition(domain.StatusCancelled); err != nil {
		return nil, err
	}
	if err := s.repo.UpdateStatus(ctx, id, from, o.Status); err != nil {
		return nil, err
	}
	return o, nil
}

func (s *orderService) Checkout(ctx context.Context, actor uuid.UUID) (*domain.Order, error) {
	if actor == uuid.Nil {
		return nil, ErrInvalidInput
	}
	var order *domain.Order
	err := s.tx.WithinTransaction(ctx, func(ctx context.Context) error {
		lines, err := s.carts.CheckoutActiveCart(ctx, actor)
		if err != nil {
			return err
		}
		if len(lines) == 0 {
			return port.ErrEmptyCart // rolls back the cart completion too
		}
		dl := make([]domain.Line, 0, len(lines))
		for _, l := range lines {
			dl = append(dl, domain.Line{ProductID: l.ProductID, VariantID: l.VariantID, Quantity: l.Quantity, UnitPriceMinor: l.UnitPriceMinor})
		}
		o, err := domain.NewOrder(actor, dl)
		if err != nil {
			return err
		}
		if err := s.repo.Create(ctx, o); err != nil {
			return err
		}
		order = o
		return nil
	})
	if err != nil {
		return nil, err
	}
	return order, nil
}
