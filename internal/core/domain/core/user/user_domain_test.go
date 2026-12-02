package domain

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestUserJSONOmitsAuthenticationSecrets(t *testing.T) {
	b, err := json.Marshal(User{Password: "secret-password", TwoFactorSecret: "secret-totp", Username: "example"})
	if err != nil {
		t.Fatal(err)
	}
	for _, secret := range []string{"secret-password", "secret-totp", "password", "two_factor_secret"} {
		if strings.Contains(string(b), secret) {
			t.Fatalf("user JSON exposes %q: %s", secret, b)
		}
	}
	if !strings.Contains(string(b), "example") {
		t.Fatalf("missing public field: %s", b)
	}
}
