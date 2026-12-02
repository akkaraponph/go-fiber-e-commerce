package repository

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/refactorroom/go-fiber-e-commerce/internal/application/domain/commerce"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/storefront/order/adapter/repository/models"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/storefront/order/domain"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/storefront/order/port"
	"github.com/refactorroom/go-fiber-e-commerce/internal/platform/database/postgres"
)

type DetailsRepository struct{ postgres.Store }

func (r DetailsRepository) Lock(ctx context.Context, id uuid.UUID) error {
	_, err := postgres.One[models.OrderModel](r.Store, ctx, `SELECT id FROM orders WHERE id=? AND deleted_at IS NULL FOR UPDATE`, id)
	return err
}
func (r DetailsRepository) SaveBilling(ctx context.Context, b domain.BillingInfo) error {
	return r.Exec(ctx, `INSERT INTO billing_infos(user_id,order_id,address,phone,email,method) VALUES (?,?,?,?,?,?)`,
		b.UserID, b.OrderID, b.Address, b.Phone, b.Email, b.Method)
}
func (r DetailsRepository) SaveShipping(ctx context.Context, s domain.ShippingInfo) error {
	return r.Exec(ctx, `INSERT INTO shipping_infos(order_id,address,method,shipping_cost_minor) VALUES (?,?,?,?)`,
		s.OrderID, s.Address, s.Method, s.ShippingCostMinor)
}
func (r DetailsRepository) SavePayment(ctx context.Context, p domain.Payment) (domain.Payment, error) {
	return postgres.One[domain.Payment](r.Store, ctx, `INSERT INTO payments(order_id,payment_method,amount_minor,status,transaction_id)
		VALUES (?,?,?,?,?) RETURNING *`, p.OrderID, p.PaymentMethod, p.AmountMinor, p.Status, p.TransactionID)
}
func (r DetailsRepository) Payment(ctx context.Context, id uuid.UUID) (domain.Payment, error) {
	return postgres.One[domain.Payment](r.Store, ctx, `SELECT * FROM payments WHERE order_id=? AND deleted_at IS NULL`, id)
}
func (r DetailsRepository) Details(ctx context.Context, id uuid.UUID) (domain.Details, error) {
	out := domain.Details{}
	b, err := postgres.One[domain.BillingInfo](r.Store, ctx, `SELECT * FROM billing_infos WHERE order_id=? AND deleted_at IS NULL`, id)
	if err == nil {
		out.Billing = &b
	} else if !errors.Is(err, commerce.ErrMissing) {
		return out, err
	}
	sh, err := postgres.One[domain.ShippingInfo](r.Store, ctx, `SELECT * FROM shipping_infos WHERE order_id=? AND deleted_at IS NULL`, id)
	if err == nil {
		out.Shipping = &sh
	} else if !errors.Is(err, commerce.ErrMissing) {
		return out, err
	}
	p, err := r.Payment(ctx, id)
	if err == nil {
		out.Payment = &p
	} else if !errors.Is(err, commerce.ErrMissing) {
		return out, err
	}
	return out, nil
}
func (r DetailsRepository) MarkShipped(ctx context.Context, id uuid.UUID, in port.Fulfillment) error {
	err := r.Change(ctx, `UPDATE shipping_infos SET tracking_number=?,estimated_delivery_date=?,shipped_at=now(),updated_at=now()
		WHERE order_id=? AND deleted_at IS NULL AND (method='pickup' OR ? <> '')`,
		in.TrackingNumber, in.EstimatedDeliveryDate, id, in.TrackingNumber)
	if errors.Is(err, commerce.ErrMissing) {
		return commerce.ErrInvalid
	}
	return err
}
func (r DetailsRepository) MarkDelivered(ctx context.Context, id uuid.UUID) error {
	if err := r.Change(ctx, `UPDATE shipping_infos SET delivered_at=now(),updated_at=now() WHERE order_id=? AND deleted_at IS NULL`, id); err != nil {
		return err
	}
	return r.Change(ctx, `UPDATE orders SET delivery_date=now(),updated_at=now() WHERE id=? AND deleted_at IS NULL`, id)
}
func (r DetailsRepository) DeliveredProduct(ctx context.Context, user, product uuid.UUID) (bool, error) {
	type found struct{ Purchased bool }
	row, err := postgres.One[found](r.Store, ctx, `SELECT EXISTS (
		SELECT 1 FROM orders o JOIN order_items i ON i.order_id=o.id
		WHERE o.created_by=? AND o.status='delivered' AND o.deleted_at IS NULL
		  AND i.product_id=? AND i.deleted_at IS NULL
	) AS purchased`, user, product)
	return row.Purchased, err
}
func (r DetailsRepository) DeliveryDate(ctx context.Context, user, id uuid.UUID) (time.Time, error) {
	type result struct{ DeliveryDate time.Time }
	row, err := postgres.One[result](r.Store, ctx, `SELECT delivery_date FROM orders WHERE id=? AND created_by=?
		AND status='delivered' AND deleted_at IS NULL AND delivery_date IS NOT NULL`, id, user)
	return row.DeliveryDate, err
}

func (r DetailsRepository) StaffOrders(ctx context.Context, status domain.Status, limit, offset int) (port.Page[domain.Order], error) {
	q := r.Conn(ctx)
	if status != "" {
		q = q.Where("status=?", status)
	}
	return list(q, limit, offset)
}
