package ports

import (
	"context"

	"github.com/google/uuid"
	"github.com/refactorroom/go-fiber-e-commerce/internal/core/commerce"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/reviews/domain"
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

type Repository interface {
	Insert(context.Context, domain.Kind, domain.Review) (domain.Review, error)
	Product(context.Context, uuid.UUID, int, int) ([]domain.Review, error)
	Shipping(context.Context, uuid.UUID, uuid.UUID) (domain.Review, error)
	Pending(context.Context, domain.Kind, int, int) ([]domain.Review, error)
	Moderate(context.Context, domain.Kind, uuid.UUID, string) (domain.Review, error)
}
