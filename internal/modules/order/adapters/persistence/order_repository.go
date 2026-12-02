// Package persistence is the GORM driven adapter for the order module.
package persistence

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/refactorroom/go-fiber-e-commerce/internal/adapters/repository"
	"github.com/refactorroom/go-fiber-e-commerce/internal/adapters/transactors"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/order/application/ports"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/order/domain"
	"gorm.io/gorm"
)

type orderRepository struct{ db *gorm.DB }

func NewOrderRepository(db *gorm.DB) ports.OrderRepository {
	return &orderRepository{db: db}
}

// conn returns the transaction carried by ctx, or the base connection.
func (r *orderRepository) conn(ctx context.Context) *gorm.DB {
	return transactors.HelperExtractTx(ctx, r.db).WithContext(ctx)
}

func (r *orderRepository) Create(ctx context.Context, o *domain.Order) error {
	m := toModel(o)
	if err := r.conn(ctx).Create(m).Error; err != nil {
		return repository.Error(err)
	}
	*o = *m.toDomain()
	return nil
}

func (r *orderRepository) FindByID(ctx context.Context, id uuid.UUID) (*domain.Order, error) {
	var m OrderModel
	err := r.conn(ctx).Preload("Items", func(db *gorm.DB) *gorm.DB {
		return db.Order("created_at ASC, id")
	}).First(&m, "id = ?", id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ports.ErrNotFound
		}
		return nil, err
	}
	return m.toDomain(), nil
}

func (r *orderRepository) List(ctx context.Context, owner uuid.UUID, limit, offset int) (ports.Page[domain.Order], error) {
	return list(r.conn(ctx).Where("created_by = ?", owner), limit, offset)
}

func list(q *gorm.DB, limit, offset int) (ports.Page[domain.Order], error) {
	var total int64
	if err := q.Session(&gorm.Session{}).Model(&OrderModel{}).Count(&total).Error; err != nil {
		return ports.Page[domain.Order]{}, err
	}
	var ms []OrderModel
	err := q.Session(&gorm.Session{}).Preload("Items").
		Order("created_at DESC, id").Limit(limit).Offset(offset).Find(&ms).Error
	if err != nil {
		return ports.Page[domain.Order]{}, err
	}
	out := make([]domain.Order, 0, len(ms))
	for i := range ms {
		out = append(out, *ms[i].toDomain())
	}
	return ports.Page[domain.Order]{Items: out, Total: total, Limit: limit, Offset: offset}, nil
}

func (r *orderRepository) UpdateStatus(ctx context.Context, id uuid.UUID, from, to domain.Status) error {
	res := r.conn(ctx).Model(&OrderModel{}).
		Where("id = ? AND status = ?", id, string(from)).Update("status", string(to))
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return ports.ErrConflict
	}
	return nil
}
