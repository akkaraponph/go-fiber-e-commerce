package utils_test

import (
	"slices"
	"testing"

	"github.com/refactorroom/go-fiber-e-commerce/internal/shared/utils"
)

func TestMapSlice(t *testing.T) {
	if got := utils.MapSlice[int, int](nil, func(v int) int { return v * 2 }); got != nil {
		t.Fatalf("expected nil for nil input, got %v", got)
	}
	if got := utils.MapSlice([]int{}, func(v int) int { return v * 2 }); got == nil || len(got) != 0 {
		t.Fatalf("expected empty non-nil slice, got %#v", got)
	}
	got := utils.MapSlice([]int{1, 2, 3}, func(v int) int { return v * 10 })
	if !slices.Equal(got, []int{10, 20, 30}) {
		t.Fatalf("got %v, want [10 20 30]", got)
	}
}

func TestConvertSlice(t *testing.T) {
	type src struct{ N int }
	if got := utils.ConvertSlice[src, int](nil, func(s *src) int { return s.N }); got != nil {
		t.Fatalf("expected nil for nil input, got %v", got)
	}
	got := utils.ConvertSlice([]src{{N: 2}, {N: 5}}, func(s *src) int { return s.N + 1 })
	if !slices.Equal(got, []int{3, 6}) {
		t.Fatalf("got %v, want [3 6]", got)
	}
}

func TestFilterSlice(t *testing.T) {
	if got := utils.FilterSlice[int](nil, func(v int) bool { return true }); got != nil {
		t.Fatalf("expected nil for nil input, got %v", got)
	}
	got := utils.FilterSlice([]int{1, 2, 3, 4}, func(v int) bool { return v%2 == 0 })
	if !slices.Equal(got, []int{2, 4}) {
		t.Fatalf("got %v, want [2 4]", got)
	}
}

func TestContains(t *testing.T) {
	if !utils.Contains([]string{"a", "b", "c"}, "b") {
		t.Fatal("expected Contains to return true")
	}
	if utils.Contains([]string{"a", "b", "c"}, "z") {
		t.Fatal("expected Contains to return false")
	}
	if utils.Contains[int](nil, 1) {
		t.Fatal("expected Contains on nil slice to return false")
	}
}
