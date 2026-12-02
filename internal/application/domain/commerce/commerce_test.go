package commerce_test

import (
	"errors"
	"fmt"
	"testing"

	"github.com/google/uuid"
	commerce "github.com/refactorroom/go-fiber-e-commerce/internal/application/domain/commerce"
)

func TestActorRequire(t *testing.T) {
	perms := map[string]bool{commerce.ReadAudit: true}
	for _, tc := range []struct {
		name  string
		actor commerce.Actor
		want  error
	}{
		{"zero ID is checked before permission", commerce.Actor{Permissions: perms}, commerce.ErrUnauthorized},
		{"missing permission", commerce.Actor{ID: uuid.New()}, commerce.ErrDenied},
		{"allowed", commerce.Actor{ID: uuid.New(), Permissions: perms}, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := tc.actor.Require(commerce.ReadAudit); !errors.Is(err, tc.want) || (tc.want == nil && err != nil) {
				t.Fatalf("Require = %v, want %v", err, tc.want)
			}
		})
	}
}

func TestSentinelMessagesAndIdentity(t *testing.T) {
	for err, msg := range map[error]string{
		commerce.ErrInvalid: "invalid input", commerce.ErrMissing: "resource not found",
		commerce.ErrConflict: "resource conflicts with its current state", commerce.ErrDenied: "permission denied",
		commerce.ErrUnauthorized: "invalid or expired credentials", commerce.ErrUnavailable: "integration unavailable",
	} {
		if err.Error() != msg || !errors.Is(fmt.Errorf("wrapped: %w", err), err) {
			t.Fatalf("%q changed or lost identity when wrapped", msg)
		}
	}
}
