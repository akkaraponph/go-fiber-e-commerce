package app

import (
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/refactorroom/go-fiber-e-commerce/pkg/configs"
)

func TestDevAuthDisabledOutsideDevelopment(t *testing.T) {
	originalEnv, originalAuth := configs.APP_ENV, configs.DEV_AUTH
	t.Cleanup(func() { configs.APP_ENV, configs.DEV_AUTH = originalEnv, originalAuth })
	for _, environment := range []string{"production", "", "staging"} {
		t.Run(environment, func(t *testing.T) {
			configs.APP_ENV, configs.DEV_AUTH = environment, true
			app := AppContainer(fiber.New(), nil)
			req := httptest.NewRequest("GET", "/v1/orders/", nil)
			req.Header.Set("X-User-ID", "a24ae81d-4533-49d8-a093-b5b784726dcc")
			resp, err := app.Test(req, fiber.TestConfig{Timeout: 0})
			if err != nil {
				t.Fatal(err)
			}
			if resp.StatusCode != fiber.StatusUnauthorized {
				t.Fatalf("status = %d, want 401", resp.StatusCode)
			}
		})
	}
}
