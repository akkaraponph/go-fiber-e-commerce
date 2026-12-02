package utils_test

import (
	"testing"

	"github.com/refactorroom/go-fiber-e-commerce/internal/shared/utils"
)

func TestStringHelpers(t *testing.T) {
	if got := utils.TrimLower("  HeLLo@Example.COM \t"); got != "hello@example.com" {
		t.Fatalf("TrimLower = %q", got)
	}
	if got := utils.TrimUpper("  save10 \n"); got != "SAVE10" {
		t.Fatalf("TrimUpper = %q", got)
	}
	for _, tc := range []struct {
		in   string
		want bool
	}{
		{"", true},
		{"  \t\n ", true},
		{"a", false},
		{" a ", false},
	} {
		if got := utils.IsBlank(tc.in); got != tc.want {
			t.Fatalf("IsBlank(%q) = %v, want %v", tc.in, got, tc.want)
		}
	}
	if got := utils.FirstNonBlank("", "   ", "first", "second"); got != "first" {
		t.Fatalf("FirstNonBlank = %q, want %q", got, "first")
	}
	if got := utils.FirstNonBlank("", "\t"); got != "" {
		t.Fatalf("FirstNonBlank = %q, want empty string", got)
	}
}
