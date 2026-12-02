package helpers_test

import (
	"errors"
	"fmt"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/refactorroom/go-fiber-e-commerce/internal/shared/helpers"
	commerce "github.com/refactorroom/go-fiber-e-commerce/internal/application/domain/commerce"
)

func TestErrorMapsWrappedCommerceErrors(t *testing.T) {
	for err, status := range map[error]int{
		commerce.ErrInvalid: 400, commerce.ErrMissing: 404, commerce.ErrConflict: 409,
		commerce.ErrDenied: 403, commerce.ErrUnauthorized: 401, commerce.ErrUnavailable: 503,
	} {
		var fe *fiber.Error
		if got := helpers.Error(fmt.Errorf("context: %w", err)); !errors.As(got, &fe) || fe.Code != status {
			t.Fatalf("%v mapped to %v, want %d", err, got, status)
		}
	}
}
