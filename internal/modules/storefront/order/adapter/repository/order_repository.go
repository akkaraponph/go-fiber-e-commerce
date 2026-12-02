// Package persistence is the GORM driven adapter for the order module.
package repository

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/storefront/order/adapter/repository/models"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/storefront/order/domain"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/storefront/order/port"
	"github.com/refactorroom/go-fiber-e-commerce/internal/platform/database/postgres"
	"gorm.io/gorm"
)

type orderRepository struct{ postgres.Store }

func NewOrderRepository(store postgres.Store) port.OrderRepository {
	return &orderRepository{Store: store}
}

func (r *orderRepository) Create(ctx context.Context, o *domain.Order) error {
	m := toModel(o)
	if err := r.Conn(ctx).Create(m).Error; err != nil {
		return postgres.Error(err)
	}
	*o = *toDomain(m)
	return nil
}

func (r *orderRepository) FindByID(ctx context.Context, id uuid.UUID) (*domain.Order, error) {
	var m models.OrderModel
	err := r.Conn(ctx).Preload("Items", func(db *gorm.DB) *gorm.DB {
		return db.Order("created_at ASC, id")
	}).First(&m, "id = ?", id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, port.ErrNotFound
		}
		return nil, err
	}
	return toDomain(&m), nil
}

func (r *orderRepository) List(ctx context.Context, owner uuid.UUID, limit, offset int) (port.Page[domain.Order], error) {
	return list(r.Conn(ctx).Where("created_by = ?", owner), limit, offset)
}

func list(q *gorm.DB, limit, offset int) (port.Page[domain.Order], error) {
	var total int64
	if err := q.Session(&gorm.Session{}).Model(&models.OrderModel{}).Count(&total).Error; err != nil {
		return port.Page[domain.Order]{}, err
	}
	var ms []models.OrderModel
	err := q.Session(&gorm.Session{}).Preload("Items").
		Order("created_at DESC, id").Limit(limit).Offset(offset).Find(&ms).Error
	if err != nil {
		return port.Page[domain.Order]{}, err
	}
	out := make([]domain.Order, 0, len(ms))
	for i := range ms {
		out = append(out, *toDomain(&ms[i]))
	}
	return port.Page[domain.Order]{Items: out, Total: total, Limit: limit, Offset: offset}, nil
}

func (r *orderRepository) UpdateStatus(ctx context.Context, id uuid.UUID, from, to domain.Status) error {
	res := r.Conn(ctx).Model(&models.OrderModel{}).
		Where("id = ? AND status = ?", id, string(from)).Update("status", string(to))
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return port.ErrConflict
	}
	return nil
}
