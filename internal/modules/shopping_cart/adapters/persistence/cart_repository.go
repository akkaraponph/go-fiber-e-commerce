// Package persistence is the GORM driven adapter for the shopping-cart module.
package persistence

import (
	"context"
	"errors"

	"github.com/billowdev/go-fiber-e-commerce/internal/modules/shopping_cart/application/ports"
	"github.com/billowdev/go-fiber-e-commerce/internal/modules/shopping_cart/domain"
	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type cartRepository struct{ db *gorm.DB }

func NewCartRepository(db *gorm.DB) ports.CartRepository {
	return &cartRepository{db: db}
}

func (r *cartRepository) Create(ctx context.Context, c *domain.Cart) error {
	m := &CartModel{ID: c.ID, UserID: c.UserID, Status: c.Status}
	if err := r.db.WithContext(ctx).Omit("Items").Create(m).Error; err != nil {
		return err
	}
	*c = *m.toDomain()
	return nil
}

func (r *cartRepository) FindByID(ctx context.Context, id uuid.UUID) (*domain.Cart, error) {
	var m CartModel
	err := r.db.WithContext(ctx).Preload("Items", func(db *gorm.DB) *gorm.DB {
		return db.Order("created_at ASC")
	}).First(&m, "id = ?", id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ports.ErrNotFound
		}
		return nil, err
	}
	return m.toDomain(), nil
}

// AddItem inserts the item, or adds its quantity to an existing line for the
// same product and variant. The cart row is locked for the transaction so
// concurrent calls cannot create duplicate lines. It returns ports.ErrNotFound
// if the cart does not exist; on success item holds the stored line.
func (r *cartRepository) AddItem(ctx context.Context, item *domain.CartItem) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var cart CartModel
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Select("id").First(&cart, "id = ?", item.CartID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ports.ErrNotFound
			}
			return err
		}
		q := tx.Where("cart_id = ? AND product_id = ?", item.CartID, item.ProductID)
		if item.VariantID == uuid.Nil {
			q = q.Where("variant_id IS NULL")
		} else {
			q = q.Where("variant_id = ?", item.VariantID)
		}
		var existing CartItemModel
		err := q.First(&existing).Error
		switch {
		case err == nil:
			existing.Quantity += item.Quantity
			existing.UnitPrice = item.UnitPrice
			if err := tx.Save(&existing).Error; err != nil {
				return err
			}
			*item = existing.toDomain()
			return nil
		case errors.Is(err, gorm.ErrRecordNotFound):
			m := itemToModel(item)
			if err := tx.Create(m).Error; err != nil {
				return err
			}
			*item = m.toDomain()
			return nil
		default:
			return err
		}
	})
}
