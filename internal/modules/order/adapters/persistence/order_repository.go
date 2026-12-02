// Package persistence is the GORM driven adapter for the order module.
package persistence

import (
	"context"
	"errors"

	"github.com/billowdev/go-fiber-e-commerce/internal/modules/order/application/ports"
	"github.com/billowdev/go-fiber-e-commerce/internal/modules/order/domain"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type orderRepository struct{ db *gorm.DB }

func NewOrderRepository(db *gorm.DB) ports.OrderRepository {
	return &orderRepository{db: db}
}

func (r *orderRepository) Create(ctx context.Context, o *domain.Order) error {
	m := toModel(o)
	if err := r.db.WithContext(ctx).Create(m).Error; err != nil {
		return err
	}
	*o = *m.toDomain()
	return nil
}

func (r *orderRepository) FindByID(ctx context.Context, id uuid.UUID) (*domain.Order, error) {
	var m OrderModel
	if err := r.db.WithContext(ctx).First(&m, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ports.ErrNotFound
		}
		return nil, err
	}
	return m.toDomain(), nil
}

func (r *orderRepository) List(ctx context.Context, limit, offset int) (ports.Page[domain.Order], error) {
	var total int64
	if err := r.db.WithContext(ctx).Model(&OrderModel{}).Count(&total).Error; err != nil {
		return ports.Page[domain.Order]{}, err
	}
	var ms []OrderModel
	err := r.db.WithContext(ctx).Order("created_at DESC, id").Limit(limit).Offset(offset).Find(&ms).Error
	if err != nil {
		return ports.Page[domain.Order]{}, err
	}
	out := make([]domain.Order, 0, len(ms))
	for i := range ms {
		out = append(out, *ms[i].toDomain())
	}
	return ports.Page[domain.Order]{Items: out, Total: total, Limit: limit, Offset: offset}, nil
}
