package accounts

import (
	"encoding/base64"
	"strings"
	"testing"

	"github.com/refactorroom/go-fiber-e-commerce/internal/platform/database/postgres"
)

func TestNewRequires32ByteJWTSigningKey(t *testing.T) {
	tests := []struct {
		name string
		key  string
	}{
		{name: "missing"},
		{name: "not base64", key: "not a key"},
		{name: "too short", key: base64.StdEncoding.EncodeToString([]byte(strings.Repeat("x", 31)))},
		{name: "too long", key: base64.StdEncoding.EncodeToString([]byte(strings.Repeat("x", 33)))},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if _, err := New(postgres.Store{}, nil, nil, Options{JWTSigningKey: test.key}); err == nil {
				t.Fatal("New() accepted invalid signing key")
			}
		})
	}

	key := base64.StdEncoding.EncodeToString([]byte("0123456789abcdef0123456789abcdef"))
	if _, err := New(postgres.Store{}, nil, nil, Options{JWTSigningKey: key}); err != nil {
		t.Fatalf("New() rejected valid 32-byte signing key: %v", err)
	}
}
