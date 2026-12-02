// Package persistence is the GORM driven adapter for the shopping-cart module.
package persistence

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/refactorroom/go-fiber-e-commerce/internal/adapters/transactors"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/shopping_cart/api"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/shopping_cart/application/ports"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/shopping_cart/domain"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type cartRepository struct{ db *gorm.DB }

func NewCartRepository(db *gorm.DB) ports.CartRepository {
	return &cartRepository{db: db}
}

// conn returns the transaction carried by ctx, or the base connection.
func (r *cartRepository) conn(ctx context.Context) *gorm.DB {
	return transactors.HelperExtractTx(ctx, r.db).WithContext(ctx)
}

func (r *cartRepository) Create(ctx context.Context, c *domain.Cart) error {
	m := &CartModel{ID: c.ID, UserID: c.UserID, Status: c.Status}
	if err := r.conn(ctx).Omit("Items").Create(m).Error; err != nil {
		return err
	}
	*c = *m.toDomain()
	return nil
}

func (r *cartRepository) FindByID(ctx context.Context, id uuid.UUID) (*domain.Cart, error) {
	var m CartModel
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

// AddItem locks the cart row for the transaction so concurrent calls (and a
// concurrent checkout) serialize; no duplicate lines are created.
func (r *cartRepository) AddItem(ctx context.Context, item *domain.CartItem) error {
	return r.conn(ctx).Transaction(func(tx *gorm.DB) error {
		var cart CartModel
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Select("id", "status").First(&cart, "id = ?", item.CartID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ports.ErrNotFound
			}
			return err
		}
		if cart.Status != domain.StatusActive {
			return ports.ErrNotActive
		}
		q := tx.Where("cart_id = ? AND product_id = ?", item.CartID, item.ProductID)
		if item.VariantID == uuid.Nil {
			q = q.Where("variant_id IS NULL")
		} else {
			q = q.Where("variant_id = ?", item.VariantID)
		}
		var existing []CartItemModel
		if err := q.Limit(1).Find(&existing).Error; err != nil {
			return err
		}
		if len(existing) == 1 {
			m := existing[0]
			m.Quantity += item.Quantity
			m.UnitPriceMinor = item.UnitPriceMinor
			if err := tx.Save(&m).Error; err != nil {
				return err
			}
			*item = m.toDomain()
			return nil
		}
		m := itemToModel(item)
		if err := tx.Create(m).Error; err != nil {
			return err
		}
		*item = m.toDomain()
		return nil
	})
}

func (r *cartRepository) CheckoutActive(ctx context.Context, userID uuid.UUID) (*domain.Cart, error) {
	var out *domain.Cart
	err := r.conn(ctx).Transaction(func(tx *gorm.DB) error {
		var m CartModel
		err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("user_id = ? AND status = ?", userID, domain.StatusActive).
			Order("created_at DESC, id").First(&m).Error
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return api.ErrNoActiveCart
			}
			return err
		}
		if err := tx.Model(&CartModel{}).Where("id = ?", m.ID).Update("status", domain.StatusCompleted).Error; err != nil {
			return err
		}
		m.Status = domain.StatusCompleted
		if err := tx.Where("cart_id = ?", m.ID).Order("created_at ASC, id").Find(&m.Items).Error; err != nil {
			return err
		}
		out = m.toDomain()
		return nil
	})
	return out, err
}
