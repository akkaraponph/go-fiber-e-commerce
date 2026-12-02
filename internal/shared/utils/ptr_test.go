package utils_test

import (
	"testing"

	"github.com/refactorroom/go-fiber-e-commerce/internal/shared/utils"
)

func TestPtrAndDeref(t *testing.T) {
	p := utils.Ptr("hello")
	if p == nil || *p != "hello" {
		t.Fatalf("Ptr returned %v", p)
	}
	if got := utils.Deref(p); got != "hello" {
		t.Fatalf("Deref = %q, want %q", got, "hello")
	}
	if got := utils.Deref[string](nil); got != "" {
		t.Fatalf("Deref(nil) = %q, want empty", got)
	}
	if got := utils.DerefOr(p, "fallback"); got != "hello" {
		t.Fatalf("DerefOr(non-nil) = %q, want %q", got, "hello")
	}
	if got := utils.DerefOr[string](nil, "fallback"); got != "fallback" {
		t.Fatalf("DerefOr(nil) = %q, want %q", got, "fallback")
	}
}
