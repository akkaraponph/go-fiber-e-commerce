// Package persistence is the GORM driven adapter for the shopping-cart module.
package repository

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/refactorroom/go-fiber-e-commerce/internal/application/domain/commerce"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/storefront/shopping_cart/adapter/repository/models"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/storefront/shopping_cart/api"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/storefront/shopping_cart/domain"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/storefront/shopping_cart/port"
	"github.com/refactorroom/go-fiber-e-commerce/internal/platform/database/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type cartRepository struct{ postgres.Store }

func NewCartRepository(store postgres.Store) port.EditableRepository {
	return &cartRepository{Store: store}
}

func (r *cartRepository) Create(ctx context.Context, c *domain.Cart) error {
	return r.Conn(ctx).Transaction(func(tx *gorm.DB) error {
		if c.Status == domain.StatusActive {
			if err := tx.Exec("SELECT pg_advisory_xact_lock(hashtextextended(?, 912733))", c.UserID.String()).Error; err != nil {
				return err
			}
			existing, err := findActive(tx, c.UserID)
			if err == nil {
				*c = *existing
				return nil
			}
			if !errors.Is(err, port.ErrNotFound) {
				return err
			}
		}
		m := &models.CartModel{ID: c.ID, UserID: c.UserID, Status: c.Status}
		if err := tx.Omit("Items").Create(m).Error; err != nil {
			return postgres.Error(err)
		}
		*c = *cartToDomain(m)
		return nil
	})
}

func findActive(db *gorm.DB, owner uuid.UUID) (*domain.Cart, error) {
	var m models.CartModel
	err := db.Preload("Items", func(db *gorm.DB) *gorm.DB { return db.Order("created_at,id") }).
		Where("user_id=? AND status=?", owner, domain.StatusActive).Order("created_at DESC,id").First(&m).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, port.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return cartToDomain(&m), nil
}

func (r *cartRepository) FindActive(ctx context.Context, owner uuid.UUID) (*domain.Cart, error) {
	return findActive(r.Conn(ctx), owner)
}

func (r *cartRepository) FindByID(ctx context.Context, id uuid.UUID) (*domain.Cart, error) {
	var m models.CartModel
	err := r.Conn(ctx).Preload("Items", func(db *gorm.DB) *gorm.DB {
		return db.Order("created_at ASC, id")
	}).First(&m, "id = ?", id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, port.ErrNotFound
		}
		return nil, err
	}
	return cartToDomain(&m), nil
}

// AddItem locks the cart row for the transaction so concurrent calls (and a
// concurrent checkout) serialize; no duplicate lines are created.
func (r *cartRepository) AddItem(ctx context.Context, item *domain.CartItem) error {
	return r.Conn(ctx).Transaction(func(tx *gorm.DB) error {
		if err := lockActiveCart(tx, item.CartID); err != nil {
			return err
		}
		q := tx.Where("cart_id = ? AND product_id = ?", item.CartID, item.ProductID)
		if item.VariantID == uuid.Nil {
			q = q.Where("variant_id IS NULL")
		} else {
			q = q.Where("variant_id = ?", item.VariantID)
		}
		var existing []models.CartItemModel
		if err := q.Limit(1).Find(&existing).Error; err != nil {
			return err
		}
		if len(existing) == 1 {
			m := existing[0]
			if m.Quantity > 10_000-item.Quantity {
				return commerce.ErrInvalid
			}
			m.Quantity += item.Quantity
			m.UnitPriceMinor = item.UnitPriceMinor
			if err := tx.Save(&m).Error; err != nil {
				return err
			}
			*item = itemToDomain(&m)
			return nil
		}
		m := itemToModel(item)
		if err := tx.Create(m).Error; err != nil {
			return postgres.Error(err)
		}
		*item = itemToDomain(m)
		return nil
	})
}

func (r *cartRepository) CheckoutActive(ctx context.Context, userID uuid.UUID) (*domain.Cart, error) {
	var out *domain.Cart
	err := r.Conn(ctx).Transaction(func(tx *gorm.DB) error {
		var m models.CartModel
		err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("user_id = ? AND status = ?", userID, domain.StatusActive).
			Order("created_at DESC, id").First(&m).Error
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return api.ErrNoActiveCart
			}
			return err
		}
		if err := tx.Model(&models.CartModel{}).Where("id = ?", m.ID).Update("status", domain.StatusCompleted).Error; err != nil {
			return err
		}
		m.Status = domain.StatusCompleted
		if err := tx.Where("cart_id = ?", m.ID).Order("created_at ASC, id").Find(&m.Items).Error; err != nil {
			return err
		}
		out = cartToDomain(&m)
		return nil
	})
	return out, err
}

func lockActiveCart(tx *gorm.DB, id uuid.UUID) error {
	var cart models.CartModel
	err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Select("id", "status").First(&cart, "id=?", id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return port.ErrNotFound
	}
	if err != nil {
		return err
	}
	if cart.Status != domain.StatusActive {
		return port.ErrNotActive
	}
	return nil
}

func (r *cartRepository) SetQuantity(ctx context.Context, cart, id uuid.UUID, quantity int) (*domain.CartItem, error) {
	var out *domain.CartItem
	err := r.Conn(ctx).Transaction(func(tx *gorm.DB) error {
		if err := lockActiveCart(tx, cart); err != nil {
			return err
		}
		var item models.CartItemModel
		err := tx.First(&item, "id=? AND cart_id=?", id, cart).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return port.ErrNotFound
		}
		if err != nil {
			return err
		}
		if err := tx.Model(&item).Update("quantity", quantity).Error; err != nil {
			return err
		}
		row := itemToDomain(&item)
		out = &row
		return nil
	})
	return out, err
}

func (r *cartRepository) RemoveItem(ctx context.Context, cart, id uuid.UUID) error {
	return r.Conn(ctx).Transaction(func(tx *gorm.DB) error {
		if err := lockActiveCart(tx, cart); err != nil {
			return err
		}
		res := tx.Where("id=? AND cart_id=?", id, cart).Delete(&models.CartItemModel{})
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return port.ErrNotFound
		}
		return nil
	})
}
