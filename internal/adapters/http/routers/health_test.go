package routers_test

import (
	"context"
	"errors"
	"io"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/refactorroom/go-fiber-e-commerce/internal/adapters"
	"github.com/refactorroom/go-fiber-e-commerce/internal/adapters/http/route"
	"github.com/refactorroom/go-fiber-e-commerce/internal/adapters/http/routers"
)

func TestHealth(t *testing.T) {
	for _, tc := range []struct {
		name string
		err  error
		code int
		body string
	}{{"up", nil, 200, `{"status":"ok","version":"` + adapters.Version() + `"}`}, {"down", errors.New("db down"), 503, ""}} {
		t.Run(tc.name, func(t *testing.T) {
			app := fiber.New()
			route.Mount(app, routers.Health(func(context.Context) error { return tc.err }))
			res, err := app.Test(httptest.NewRequest("GET", "/health", nil))
			if err != nil {
				t.Fatal(err)
			}
			body, _ := io.ReadAll(res.Body)
			if res.StatusCode != tc.code || (tc.body != "" && string(body) != tc.body) {
				t.Fatalf("status %d body %s", res.StatusCode, body)
			}
		})
	}
}
