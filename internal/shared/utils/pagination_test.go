package utils_test

import (
	"testing"

	"github.com/refactorroom/go-fiber-e-commerce/internal/shared/utils"
)

func TestNormalizePage(t *testing.T) {
	for _, tc := range []struct {
		name                  string
		limit, offset         int
		wantLimit, wantOffset int
	}{
		{"valid", 10, 5, 10, 5},
		{"min bound", 1, 0, 1, 0},
		{"max bound", utils.MaxPageLimit, 10, utils.MaxPageLimit, 10},
		{"zero limit defaults", 0, 5, utils.DefaultPageLimit, 5},
		{"negative limit defaults", -3, 2, utils.DefaultPageLimit, 2},
		{"over max defaults", utils.MaxPageLimit + 1, 0, utils.DefaultPageLimit, 0},
		{"negative offset clamps", 15, -4, 15, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			gotLimit, gotOffset := utils.NormalizePage(tc.limit, tc.offset)
			if gotLimit != tc.wantLimit || gotOffset != tc.wantOffset {
				t.Fatalf("NormalizePage(%d, %d) = (%d, %d), want (%d, %d)",
					tc.limit, tc.offset, gotLimit, gotOffset, tc.wantLimit, tc.wantOffset)
			}
		})
	}
}
