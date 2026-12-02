package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

const (
	TNOrder     = "orders"
	TNOrderItem = "order_items"
)

// OrderModel is the GORM mapping of an order row.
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

// OrderItemModel is the GORM mapping of an order item row.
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
