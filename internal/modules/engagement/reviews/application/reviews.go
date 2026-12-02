package application

import (
	"context"
	"strings"

	"github.com/google/uuid"
	"github.com/refactorroom/go-fiber-e-commerce/internal/application/domain/commerce"
	commerceports "github.com/refactorroom/go-fiber-e-commerce/internal/application/ports/commerce"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/engagement/reviews/domain"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/engagement/reviews/port"
)

type Reviews struct {
	repo   port.Repository
	orders port.Purchases
	tx     commerceports.Transactor
	audit  commerceports.Auditor
}

func NewReviewService(r port.Repository, o port.Purchases, t commerceports.Transactor, a commerceports.Auditor) *Reviews {
	return &Reviews{repo: r, orders: o, tx: t, audit: a}
}
func (s *Reviews) Create(ctx context.Context, kind domain.Kind, owner, id uuid.UUID, in port.Input) (out domain.Review, err error) {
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
