package port

import (
	"context"

	"github.com/google/uuid"
	"github.com/refactorroom/go-fiber-e-commerce/internal/application/domain/commerce"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/engagement/reviews/domain"
)

type Input struct {
	Rating  int    `json:"rating"`
	Comment string `json:"comment"`
}

type Reviews interface {
	Create(context.Context, domain.Kind, uuid.UUID, uuid.UUID, Input) (domain.Review, error)
	Product(context.Context, uuid.UUID, int, int) ([]domain.Review, error)
	Shipping(context.Context, uuid.UUID, uuid.UUID) (domain.Review, error)
	Pending(context.Context, commerce.Actor, domain.Kind, int, int) ([]domain.Review, error)
	Moderate(context.Context, commerce.Actor, domain.Kind, uuid.UUID, string) (domain.Review, error)
}
