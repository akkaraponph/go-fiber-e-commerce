package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

const (
	TNCart     = "carts"
	TNCartItem = "cart_items"
)

// CartModel is the GORM mapping of a cart row.
type CartModel struct {
	ID        uuid.UUID       `gorm:"type:uuid;primaryKey;default:uuid_generate_v4()"`
	UserID    uuid.UUID       `gorm:"type:uuid;not null"`
	Status    string          `gorm:"size:50;not null"`
	CreatedAt time.Time       `gorm:"default:CURRENT_TIMESTAMP"`
	UpdatedAt time.Time       `gorm:"default:CURRENT_TIMESTAMP"`
	DeletedAt gorm.DeletedAt  `gorm:"index"`
	Items     []CartItemModel `gorm:"foreignKey:CartID"`
}

func (CartModel) TableName() string { return TNCart }

// CartItemModel is the GORM mapping of a cart item row. VariantID is NULL when
// the domain value is uuid.Nil.
type CartItemModel struct {
	ID             uuid.UUID  `gorm:"type:uuid;primaryKey;default:uuid_generate_v4()"`
	CartID         uuid.UUID  `gorm:"type:uuid;not null;index"`
	ProductID      uuid.UUID  `gorm:"type:uuid;not null"`
	VariantID      *uuid.UUID `gorm:"type:uuid"`
	Quantity       int        `gorm:"not null"`
	UnitPriceMinor int64      `gorm:"not null"`
	DiscountMinor  int64
	CreatedAt      time.Time      `gorm:"default:CURRENT_TIMESTAMP"`
	UpdatedAt      time.Time      `gorm:"default:CURRENT_TIMESTAMP"`
	DeletedAt      gorm.DeletedAt `gorm:"index"`
}

func (CartItemModel) TableName() string { return TNCartItem }
