package persistence

import (
	"time"

	"github.com/google/uuid"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/order/domain"
	"gorm.io/gorm"
)

const (
	TNOrder     = "orders"
	TNOrderItem = "order_items"
)

// OrderModel is the GORM mapping of domain.Order.
type OrderModel struct {
	ID            uuid.UUID `gorm:"type:uuid;primaryKey;default:uuid_generate_v4()"`
	TotalAmount   int64     `gorm:"not null"`
	SubtotalMinor int64     `gorm:"not null;default:0"`
	DiscountMinor int64     `gorm:"not null;default:0"`
	ShippingMinor int64     `gorm:"not null;default:0"`
	StockReserved bool      `gorm:"not null;default:false"`
	Status        string    `gorm:"size:50;not null"`
	OrderDate     time.Time `gorm:"default:CURRENT_TIMESTAMP"`
	DeliveryDate  *time.Time
	CreatedBy     uuid.UUID        `gorm:"type:uuid;not null;index"`
	CreatedAt     time.Time        `gorm:"default:CURRENT_TIMESTAMP"`
	UpdatedAt     time.Time        `gorm:"default:CURRENT_TIMESTAMP"`
	DeletedAt     gorm.DeletedAt   `gorm:"index"`
	Items         []OrderItemModel `gorm:"foreignKey:OrderID"`
}

func (OrderModel) TableName() string { return TNOrder }

// OrderItemModel is the GORM mapping of domain.OrderItem.
type OrderItemModel struct {
	ID             uuid.UUID      `gorm:"type:uuid;primaryKey;default:uuid_generate_v4()"`
	OrderID        uuid.UUID      `gorm:"type:uuid;not null;index"`
	ProductID      uuid.UUID      `gorm:"type:uuid;not null"`
	VariantID      *uuid.UUID     `gorm:"type:uuid"`
	Quantity       int            `gorm:"not null"`
	UnitPriceMinor int64          `gorm:"not null"`
	TotalMinor     int64          `gorm:"not null"`
	CreatedAt      time.Time      `gorm:"default:CURRENT_TIMESTAMP"`
	UpdatedAt      time.Time      `gorm:"default:CURRENT_TIMESTAMP"`
	DeletedAt      gorm.DeletedAt `gorm:"index"`
}

func (OrderItemModel) TableName() string { return TNOrderItem }

func toModel(o *domain.Order) *OrderModel {
	m := &OrderModel{
		ID: o.ID, TotalAmount: o.TotalAmount, Status: string(o.Status), OrderDate: o.OrderDate,
		SubtotalMinor: o.SubtotalMinor, DiscountMinor: o.DiscountMinor, ShippingMinor: o.ShippingMinor, StockReserved: o.StockReserved,
		DeliveryDate: o.DeliveryDate, CreatedBy: o.CreatedBy, CreatedAt: o.CreatedAt, UpdatedAt: o.UpdatedAt,
	}
	for _, it := range o.Items {
		var variant *uuid.UUID
		if it.VariantID != uuid.Nil {
			id := it.VariantID
			variant = &id
		}
		m.Items = append(m.Items, OrderItemModel{
			ID: it.ID, ProductID: it.ProductID, VariantID: variant, Quantity: it.Quantity,
			UnitPriceMinor: it.UnitPriceMinor, TotalMinor: it.TotalMinor,
		})
	}
	return m
}

func (m *OrderModel) toDomain() *domain.Order {
	o := &domain.Order{
		ID: m.ID, TotalAmount: m.TotalAmount, Status: domain.Status(m.Status), OrderDate: m.OrderDate,
		SubtotalMinor: m.SubtotalMinor, DiscountMinor: m.DiscountMinor, ShippingMinor: m.ShippingMinor, StockReserved: m.StockReserved,
		DeliveryDate: m.DeliveryDate, CreatedBy: m.CreatedBy, CreatedAt: m.CreatedAt, UpdatedAt: m.UpdatedAt,
		Items: make([]domain.OrderItem, 0, len(m.Items)),
	}
	if !m.StockReserved && o.SubtotalMinor == 0 {
		o.SubtotalMinor = o.TotalAmount
	}
	for _, it := range m.Items {
		var variant uuid.UUID
		if it.VariantID != nil {
			variant = *it.VariantID
		}
		o.Items = append(o.Items, domain.OrderItem{
			ID: it.ID, OrderID: it.OrderID, ProductID: it.ProductID, VariantID: variant, Quantity: it.Quantity,
			UnitPriceMinor: it.UnitPriceMinor, TotalMinor: it.TotalMinor, CreatedAt: it.CreatedAt, UpdatedAt: it.UpdatedAt,
		})
	}
	return o
}
