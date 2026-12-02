package repository

import (
	"github.com/google/uuid"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/storefront/order/adapter/repository/models"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/storefront/order/domain"
)

func toModel(o *domain.Order) *models.OrderModel {
	m := &models.OrderModel{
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
		m.Items = append(m.Items, models.OrderItemModel{
			ID: it.ID, ProductID: it.ProductID, VariantID: variant, Quantity: it.Quantity,
			UnitPriceMinor: it.UnitPriceMinor, TotalMinor: it.TotalMinor,
		})
	}
	return m
}

func toDomain(m *models.OrderModel) *domain.Order {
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
