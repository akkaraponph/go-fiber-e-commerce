package ports

import (
	"context"

	"github.com/google/uuid"
	"github.com/refactorroom/go-fiber-e-commerce/internal/core/commerce"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/marketing/domain"
)

type Marketing interface {
	Create(context.Context, commerce.Actor, domain.Coupon) (domain.Coupon, error)
	List(context.Context, commerce.Actor, int, int) ([]domain.Coupon, error)
	Archive(context.Context, commerce.Actor, uuid.UUID) error
}
type Repository interface {
	Insert(context.Context, domain.Coupon) (domain.Coupon, error)
	List(context.Context, int, int) ([]domain.Coupon, error)
	Active(context.Context, string) (domain.Coupon, error)
	Archive(context.Context, uuid.UUID) error
	Apply(context.Context, uuid.UUID, uuid.UUID, int64) error
	Cancel(context.Context, uuid.UUID) error
}
