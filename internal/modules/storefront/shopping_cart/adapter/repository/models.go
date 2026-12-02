package repository

import (
	"github.com/google/uuid"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/storefront/shopping_cart/adapter/repository/models"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/storefront/shopping_cart/domain"
)

func itemToModel(i *domain.CartItem) *models.CartItemModel {
	m := &models.CartItemModel{
		ID: i.ID, CartID: i.CartID, ProductID: i.ProductID, Quantity: i.Quantity,
		UnitPriceMinor: i.UnitPriceMinor, DiscountMinor: i.DiscountMinor, CreatedAt: i.CreatedAt, UpdatedAt: i.UpdatedAt,
	}
	if i.VariantID != uuid.Nil {
		v := i.VariantID
		m.VariantID = &v
	}
	return m
}

func itemToDomain(m *models.CartItemModel) domain.CartItem {
	i := domain.CartItem{
		ID: m.ID, CartID: m.CartID, ProductID: m.ProductID, Quantity: m.Quantity,
		UnitPriceMinor: m.UnitPriceMinor, DiscountMinor: m.DiscountMinor, CreatedAt: m.CreatedAt, UpdatedAt: m.UpdatedAt,
	}
	if m.VariantID != nil {
		i.VariantID = *m.VariantID
	}
	return i
}

func cartToDomain(m *models.CartModel) *domain.Cart {
	c := &domain.Cart{
		ID: m.ID, UserID: m.UserID, Status: m.Status, CreatedAt: m.CreatedAt, UpdatedAt: m.UpdatedAt,
		Items: make([]domain.CartItem, 0, len(m.Items)),
	}
	for i := range m.Items {
		c.Items = append(c.Items, itemToDomain(&m.Items[i]))
	}
	return c
}
