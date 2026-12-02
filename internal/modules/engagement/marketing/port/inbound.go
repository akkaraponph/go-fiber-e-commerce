package port

import (
	"context"

	"github.com/google/uuid"
	"github.com/refactorroom/go-fiber-e-commerce/internal/application/domain/commerce"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/engagement/marketing/domain"
)

type Marketing interface {
	Create(context.Context, commerce.Actor, domain.Coupon) (domain.Coupon, error)
	List(context.Context, commerce.Actor, int, int) ([]domain.Coupon, error)
	Archive(context.Context, commerce.Actor, uuid.UUID) error
}
