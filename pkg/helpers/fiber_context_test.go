package helpers

import (
	"context"
	"io"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v3"
)

func TestSubjectBaseline(t *testing.T) {
	app := fiber.New()
	app.Get("/", func(c fiber.Ctx) error {
		if v := c.Query("v"); v != "" {
			c.Locals("sub", v)
		}
		ctx := HelperSetSubject(context.Background(), c)
		// NOTE: HelperSetSubject stores under its own function-local key type; the
		// package-level HelperGetSubject uses a distinct local const of the same
		// type and value, so they interoperate.
		s, err := HelperGetSubject(ctx)
		if err != nil {
			return c.SendString("ERR:" + err.Error())
		}
		return c.SendString(s)
	})
	for q, want := range map[string]string{"": "ERR:subject not found in context", "?v=abc": "abc"} {
		resp, err := app.Test(httptest.NewRequest("GET", "/"+q, nil), fiber.TestConfig{Timeout: 0})
		if err != nil {
			t.Fatal(err)
		}
		b, _ := io.ReadAll(resp.Body)
		if string(b) != want {
			t.Errorf("%q => %q want %q", q, b, want)
		}
	}
}
