package service

import (
	"context"
	"strings"

	"github.com/google/uuid"
	"github.com/refactorroom/go-fiber-e-commerce/internal/core/commerce"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/order/api"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/reviews/application/ports"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/reviews/domain"
)

type Reviews struct {
	repo   ports.Repository
	orders api.Purchases
	tx     commerce.Transactor
	audit  commerce.Auditor
}

func NewReviewService(r ports.Repository, o api.Purchases, t commerce.Transactor, a commerce.Auditor) *Reviews {
	return &Reviews{repo: r, orders: o, tx: t, audit: a}
}
func (s *Reviews) Create(ctx context.Context, kind domain.Kind, owner, id uuid.UUID, in ports.Input) (out domain.Review, err error) {
	comment := strings.TrimSpace(in.Comment)
	if owner == uuid.Nil {
		return out, commerce.ErrUnauthorized
	}
	if in.Rating < 1 || in.Rating > 5 || len(comment) > 2000 {
		return out, commerce.ErrInvalid
	}
	row := domain.Review{UserID: owner, Rating: in.Rating, Comment: comment, Status: "pending"}
	switch kind {
	case domain.Product:
		ok, err := s.orders.DeliveredProduct(ctx, owner, id)
		if err != nil {
			return out, err
		}
		if !ok {
			return out, commerce.ErrDenied
		}
		row.ProductID = id
	case domain.Shipping:
		date, err := s.orders.DeliveryDate(ctx, owner, id)
		if err != nil {
			return out, err
		}
		row.OrderID, row.DeliveryTime = id, &date
	default:
		return out, commerce.ErrInvalid
	}
	err = s.tx.WithinTransaction(ctx, func(ctx context.Context) error {
		var e error
		out, e = s.repo.Insert(ctx, kind, row)
		if e != nil {
			return e
		}
		return s.record(ctx, owner, kind, out.ID, "create")
	})
	return
}
func (s *Reviews) Product(ctx context.Context, id uuid.UUID, limit, offset int) ([]domain.Review, error) {
	return s.repo.Product(ctx, id, limit, offset)
}
func (s *Reviews) Shipping(ctx context.Context, owner, id uuid.UUID) (domain.Review, error) {
	return s.repo.Shipping(ctx, owner, id)
}
func (s *Reviews) Pending(ctx context.Context, a commerce.Actor, k domain.Kind, limit, offset int) ([]domain.Review, error) {
	if err := a.Require(commerce.ManageReviews); err != nil {
		return nil, err
	}
	if k != domain.Shipping && k != domain.Product {
		return nil, commerce.ErrInvalid
	}
	return s.repo.Pending(ctx, k, limit, offset)
}
func (s *Reviews) Moderate(ctx context.Context, a commerce.Actor, k domain.Kind, id uuid.UUID, status string) (out domain.Review, err error) {
	if err := a.Require(commerce.ManageReviews); err != nil {
		return out, err
	}
	if (k != domain.Product && k != domain.Shipping) || (status != "published" && status != "rejected") {
		return out, commerce.ErrInvalid
	}
	err = s.tx.WithinTransaction(ctx, func(ctx context.Context) error {
		var e error
		out, e = s.repo.Moderate(ctx, k, id, status)
		if e != nil {
			return e
		}
		return s.record(ctx, a.ID, k, id, status)
	})
	return
}
func (s *Reviews) record(ctx context.Context, actor uuid.UUID, k domain.Kind, id uuid.UUID, action string) error {
	return s.audit.Record(ctx, commerce.AuditEvent{EntityType: string(k) + "_review", EntityID: id, Action: action, UserID: actor})
}
