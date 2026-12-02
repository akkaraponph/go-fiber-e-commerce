package service

import (
	"context"
	"errors"

	"github.com/billowdev/go-fiber-e-commerce/internal/modules/order/application/ports"
	"github.com/billowdev/go-fiber-e-commerce/internal/modules/order/domain"
	"github.com/google/uuid"
)

const StatusPending = "pending"

var ErrInvalidInput = errors.New("invalid order input")

type orderService struct {
	repo ports.OrderRepository
}

func NewOrderService(repo ports.OrderRepository) ports.OrderService {
	return &orderService{repo: repo}
}

func (s *orderService) Create(ctx context.Context, in ports.CreateOrderInput) (*domain.Order, error) {
	if in.TotalPrice < 0 || in.CreatedBy == uuid.Nil {
		return nil, ErrInvalidInput
	}
	o := &domain.Order{TotalPrice: in.TotalPrice, Status: StatusPending, CreatedBy: in.CreatedBy}
	if err := s.repo.Create(ctx, o); err != nil {
		return nil, err
	}
	return o, nil
}

func (s *orderService) GetByID(ctx context.Context, id uuid.UUID) (*domain.Order, error) {
	return s.repo.FindByID(ctx, id)
}

func (s *orderService) List(ctx context.Context, limit, offset int) (ports.Page[domain.Order], error) {
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	if offset < 0 {
		offset = 0
	}
	page, err := s.repo.List(ctx, limit, offset)
	if err != nil {
		return ports.Page[domain.Order]{}, err
	}
	page.Limit, page.Offset = limit, offset
	return page, nil
}
