package persistence

import (
	"time"

	"github.com/billowdev/go-fiber-e-commerce/internal/modules/order/domain"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// TNOrder is the orders table name.
const TNOrder = "orders"

// OrderModel is the GORM mapping of domain.Order.
type OrderModel struct {
	ID           uuid.UUID `gorm:"type:uuid;primaryKey;default:uuid_generate_v4()"`
	TotalPrice   float64   `gorm:"type:float;not null"`
	Status       string    `gorm:"size:50;not null"`
	OrderDate    time.Time `gorm:"default:CURRENT_TIMESTAMP"`
	DeliveryDate *time.Time
	CreatedBy    uuid.UUID      `gorm:"not null"`
	CreatedAt    time.Time      `gorm:"default:CURRENT_TIMESTAMP"`
	UpdatedAt    time.Time      `gorm:"default:CURRENT_TIMESTAMP"`
	DeletedAt    gorm.DeletedAt `gorm:"index"`
}

func (OrderModel) TableName() string { return TNOrder }

func toModel(o *domain.Order) *OrderModel {
	return &OrderModel{
		ID: o.ID, TotalPrice: o.TotalPrice, Status: o.Status, OrderDate: o.OrderDate,
		DeliveryDate: o.DeliveryDate, CreatedBy: o.CreatedBy, CreatedAt: o.CreatedAt, UpdatedAt: o.UpdatedAt,
	}
}

func (m *OrderModel) toDomain() *domain.Order {
	return &domain.Order{
		ID: m.ID, TotalPrice: m.TotalPrice, Status: m.Status, OrderDate: m.OrderDate,
		DeliveryDate: m.DeliveryDate, CreatedBy: m.CreatedBy, CreatedAt: m.CreatedAt, UpdatedAt: m.UpdatedAt,
	}
}
