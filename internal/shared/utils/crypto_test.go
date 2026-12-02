package utils_test

import (
	"encoding/base64"
	"errors"
	"testing"

	"github.com/refactorroom/go-fiber-e-commerce/internal/shared/utils"
)

func TestRandomToken(t *testing.T) {
	for _, n := range []int{0, -1} {
		if _, err := utils.RandomToken(n); !errors.Is(err, utils.ErrInvalidByteLength) {
			t.Fatalf("RandomToken(%d) err = %v, want %v", n, err, utils.ErrInvalidByteLength)
		}
	}
	a, err := utils.RandomToken(32)
	if err != nil {
		t.Fatalf("RandomToken(32): %v", err)
	}
	b, err := utils.RandomToken(32)
	if err != nil {
		t.Fatalf("RandomToken(32): %v", err)
	}
	if a == b {
		t.Fatal("expected distinct random tokens")
	}
	decoded, err := base64.RawURLEncoding.DecodeString(a)
	if err != nil || len(decoded) != 32 {
		t.Fatalf("decoded token len = %d, err = %v", len(decoded), err)
	}
}

func TestSHA256HexAndConstantTimeEqual(t *testing.T) {
	const want = "2cf24dba5fb0a30e26e83b2ac5b9e29e1b161e5c1fa7425e73043362938b9824"
	if got := utils.SHA256Hex("hello"); got != want {
		t.Fatalf("SHA256Hex = %q, want %q", got, want)
	}
	if !utils.ConstantTimeEqual("secret", "secret") {
		t.Fatal("expected equal strings to match")
	}
	if utils.ConstantTimeEqual("secret", "secreX") || utils.ConstantTimeEqual("secret", "short") {
		t.Fatal("expected unequal strings not to match")
	}
}
