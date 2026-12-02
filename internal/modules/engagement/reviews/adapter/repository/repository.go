package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/engagement/reviews/domain"
	"github.com/refactorroom/go-fiber-e-commerce/internal/platform/database/postgres"
)

type Repository struct{ postgres.Store }

func (r Repository) Insert(ctx context.Context, k domain.Kind, v domain.Review) (domain.Review, error) {
	if k == domain.Shipping {
		return postgres.One[domain.Review](r.Store, ctx, `INSERT INTO shipping_reviews (order_id,user_id,rating,comment,status,delivery_time)
			VALUES (?,?,?,?,?,?) RETURNING *`, v.OrderID, v.UserID, v.Rating, v.Comment, v.Status, v.DeliveryTime)
	}
	return postgres.One[domain.Review](r.Store, ctx, `INSERT INTO reviews (product_id,user_id,rating,comment,status)
		VALUES (?,?,?,?,?) RETURNING *`, v.ProductID, v.UserID, v.Rating, v.Comment, v.Status)
}
func (r Repository) Product(ctx context.Context, id uuid.UUID, limit, offset int) ([]domain.Review, error) {
	return postgres.Many[domain.Review](r.Store, ctx, `SELECT v.* FROM reviews v JOIN products p ON v.product_id=p.id
		WHERE v.product_id=? AND v.status='published' AND v.deleted_at IS NULL AND p.deleted_at IS NULL
		ORDER BY v.created_at DESC,v.id LIMIT ? OFFSET ?`, id, limit, offset)
}
func (r Repository) Shipping(ctx context.Context, owner, id uuid.UUID) (domain.Review, error) {
	return postgres.One[domain.Review](r.Store, ctx, `SELECT * FROM shipping_reviews WHERE user_id=? AND order_id=? AND deleted_at IS NULL`, owner, id)
}
func table(k domain.Kind) string {
	if k == domain.Shipping {
		return "shipping_reviews"
	}
	return "reviews"
}
func (r Repository) Pending(ctx context.Context, k domain.Kind, limit, offset int) ([]domain.Review, error) {
	return postgres.Many[domain.Review](r.Store, ctx, `SELECT * FROM `+table(k)+` WHERE status='pending' AND deleted_at IS NULL
		ORDER BY created_at,id LIMIT ? OFFSET ?`, limit, offset)
}
func (r Repository) Moderate(ctx context.Context, k domain.Kind, id uuid.UUID, status string) (domain.Review, error) {
	return postgres.One[domain.Review](r.Store, ctx, `UPDATE `+table(k)+` SET status=?,updated_at=now()
		WHERE id=? AND deleted_at IS NULL RETURNING *`, status, id)
}
