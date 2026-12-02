package payment

import (
	"context"

	"github.com/google/uuid"
	"github.com/refactorroom/go-fiber-e-commerce/internal/application/domain/commerce"
)

// Demo simulates a successful capture with no external side effect.
type Demo struct{}

func (Demo) Charge(_ context.Context, id uuid.UUID, amount int64, method string) (string, error) {
	if id == uuid.Nil || amount < 0 || method != "demo" {
		return "", commerce.ErrInvalid
	}
	return "demo-" + id.String(), nil
}
