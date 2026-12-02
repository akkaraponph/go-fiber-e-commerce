package graphql

import (
	"context"

	"github.com/google/uuid"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/catalog/domain"
	"github.com/vektah/gqlparser/v2/gqlerror"
)

// ProductReader is the application capability needed by the GraphQL adapter.
type ProductReader interface {
	Products(context.Context, uuid.UUID, int, int) ([]domain.Product, error)
}

type Resolver struct{ ProductsReader ProductReader }

func inputError(message string) error {
	return &gqlerror.Error{Message: message, Extensions: map[string]any{"code": "BAD_USER_INPUT"}}
}
