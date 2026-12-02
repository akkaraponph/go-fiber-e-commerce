package persistence

import (
	"time"

	"github.com/google/uuid"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/shopping_cart/domain"
	"gorm.io/gorm"
)

const (
	TNCart     = "carts"
	TNCartItem = "cart_items"
)

// CartModel is the GORM mapping of domain.Cart.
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

// CartItemModel is the GORM mapping of domain.CartItem. VariantID is NULL when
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

func itemToModel(i *domain.CartItem) *CartItemModel {
	m := &CartItemModel{
		ID: i.ID, CartID: i.CartID, ProductID: i.ProductID, Quantity: i.Quantity,
		UnitPriceMinor: i.UnitPriceMinor, DiscountMinor: i.DiscountMinor, CreatedAt: i.CreatedAt, UpdatedAt: i.UpdatedAt,
	}
	if i.VariantID != uuid.Nil {
		v := i.VariantID
		m.VariantID = &v
	}
	return m
}

func (m *CartItemModel) toDomain() domain.CartItem {
	i := domain.CartItem{
		ID: m.ID, CartID: m.CartID, ProductID: m.ProductID, Quantity: m.Quantity,
		UnitPriceMinor: m.UnitPriceMinor, DiscountMinor: m.DiscountMinor, CreatedAt: m.CreatedAt, UpdatedAt: m.UpdatedAt,
	}
	if m.VariantID != nil {
		i.VariantID = *m.VariantID
	}
	return i
}

func (m *CartModel) toDomain() *domain.Cart {
	c := &domain.Cart{
		ID: m.ID, UserID: m.UserID, Status: m.Status, CreatedAt: m.CreatedAt, UpdatedAt: m.UpdatedAt,
		Items: make([]domain.CartItem, 0, len(m.Items)),
	}
	for i := range m.Items {
		c.Items = append(c.Items, m.Items[i].toDomain())
	}
	return c
}
