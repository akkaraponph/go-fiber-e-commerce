package application

import (
	"context"
	"regexp"
	"strings"

	"github.com/google/uuid"
	"github.com/refactorroom/go-fiber-e-commerce/internal/application/domain/commerce"
	commerceports "github.com/refactorroom/go-fiber-e-commerce/internal/application/ports/commerce"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/engagement/marketing/domain"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/engagement/marketing/port"
)

var codePattern = regexp.MustCompile(`^[A-Z0-9_-]{1,50}$`)

type Marketing struct {
	repo  port.Repository
	tx    commerceports.Transactor
	audit commerceports.Auditor
}

func NewMarketingService(r port.Repository, t commerceports.Transactor, a commerceports.Auditor) *Marketing {
	return &Marketing{repo: r, tx: t, audit: a}
}

func (s *Marketing) Create(ctx context.Context, a commerce.Actor, c domain.Coupon) (out domain.Coupon, err error) {
	if err := a.Require(commerce.ManageCoupons); err != nil {
		return out, err
	}
	c.Code = strings.ToUpper(strings.TrimSpace(c.Code))
	c.CreatedBy = a.ID
	if !codePattern.MatchString(c.Code) || len(c.Description) > 2000 || c.DiscountValue <= 0 ||
		c.StartDate.IsZero() || !c.EndDate.After(c.StartDate) ||
		(c.DiscountType != "fixed" && c.DiscountType != "percent") || (c.DiscountType == "percent" && c.DiscountValue > 100) {
		return out, commerce.ErrInvalid
	}
	err = s.tx.WithinTransaction(ctx, func(ctx context.Context) error {
		var e error
		out, e = s.repo.Insert(ctx, c)
		if e != nil {
			return e
		}
		return s.audit.Record(ctx, commerce.AuditEvent{EntityType: "coupon", EntityID: out.ID, Action: "create", UserID: a.ID})
	})
	return
}
func (s *Marketing) List(ctx context.Context, a commerce.Actor, limit, offset int) ([]domain.Coupon, error) {
	if err := a.Require(commerce.ManageCoupons); err != nil {
		return nil, err
	}
	return s.repo.List(ctx, limit, offset)
}
func (s *Marketing) Archive(ctx context.Context, a commerce.Actor, id uuid.UUID) error {
	if err := a.Require(commerce.ManageCoupons); err != nil {
		return err
	}
	return s.tx.WithinTransaction(ctx, func(ctx context.Context) error {
		if err := s.repo.Archive(ctx, id); err != nil {
			return err
		}
		return s.audit.Record(ctx, commerce.AuditEvent{EntityType: "coupon", EntityID: id, Action: "archive", UserID: a.ID})
	})
}
func (s *Marketing) Quote(ctx context.Context, code string, subtotal int64) (uuid.UUID, int64, error) {
	c, err := s.repo.Active(ctx, strings.ToUpper(strings.TrimSpace(code)))
	if err != nil {
		return uuid.Nil, 0, err
	}
	return c.ID, c.Discount(subtotal), nil
}
func (s *Marketing) Apply(ctx context.Context, order, coupon uuid.UUID, discount int64) error {
	return s.repo.Apply(ctx, order, coupon, discount)
}
func (s *Marketing) Cancel(ctx context.Context, order uuid.UUID) error {
	return s.repo.Cancel(ctx, order)
}
