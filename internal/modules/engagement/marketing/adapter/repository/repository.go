package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/engagement/marketing/domain"
	"github.com/refactorroom/go-fiber-e-commerce/internal/platform/database/postgres"
)

type Repository struct{ postgres.Store }

func (r Repository) Insert(ctx context.Context, c domain.Coupon) (domain.Coupon, error) {
	return postgres.One[domain.Coupon](r.Store, ctx, `INSERT INTO coupons (code,description,discount_type,discount_value,start_date,end_date,created_by)
		VALUES (?,?,?,?,?,?,?) RETURNING *`, c.Code, c.Description, c.DiscountType, c.DiscountValue, c.StartDate, c.EndDate, c.CreatedBy)
}
func (r Repository) List(ctx context.Context, limit, offset int) ([]domain.Coupon, error) {
	return postgres.Many[domain.Coupon](r.Store, ctx, `SELECT * FROM coupons WHERE deleted_at IS NULL ORDER BY created_at DESC,id LIMIT ? OFFSET ?`, limit, offset)
}
func (r Repository) Active(ctx context.Context, code string) (domain.Coupon, error) {
	return postgres.One[domain.Coupon](r.Store, ctx, `SELECT * FROM coupons
		WHERE code=? AND deleted_at IS NULL AND now()>=start_date AND now()<end_date FOR SHARE`, code)
}
func (r Repository) Archive(ctx context.Context, id uuid.UUID) error {
	return r.Change(ctx, `UPDATE coupons SET deleted_at=now(),updated_at=now() WHERE id=? AND deleted_at IS NULL`, id)
}
func (r Repository) Apply(ctx context.Context, order, coupon uuid.UUID, discount int64) error {
	return r.Exec(ctx, `INSERT INTO applied_coupons(order_id,coupon_id,discount_applied_minor) VALUES (?,?,?)`, order, coupon, discount)
}
func (r Repository) Cancel(ctx context.Context, order uuid.UUID) error {
	return r.Exec(ctx, `UPDATE applied_coupons SET status='cancelled' WHERE order_id=? AND status='applied'`, order)
}
