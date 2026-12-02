package handlers_test

import (
	"context"
	"errors"
	"io"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/refactorroom/go-fiber-e-commerce/internal/adapters"
	"github.com/refactorroom/go-fiber-e-commerce/internal/adapters/http/handlers"
	commerce "github.com/refactorroom/go-fiber-e-commerce/internal/application/domain/commerce"
)

// Handlers are usable without any route table: they are mounted here by hand.
func TestHealthHandlerWithoutRouter(t *testing.T) {
	app := fiber.New()
	app.Get("/up", handlers.Health(func(context.Context) error { return nil }))
	app.Get("/down", handlers.Health(func(context.Context) error { return errors.New("down") }))

	res, err := app.Test(httptest.NewRequest("GET", "/up", nil))
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(res.Body)
	want := `{"status":"ok","version":"` + adapters.Version() + `"}`
	if res.StatusCode != 200 || string(body) != want {
		t.Fatalf("status %d body %s, want 200 %s", res.StatusCode, body, want)
	}

	res, err = app.Test(httptest.NewRequest("GET", "/down", nil))
	if err != nil || res.StatusCode != 503 {
		t.Fatalf("status %v err %v", res, err)
	}
}

type reader struct{ called bool }

func (r *reader) AuditEntries(context.Context, int, int) ([]commerce.AuditEntry, error) {
	r.called = true
	return nil, nil
}

func TestAuditHandlerRequiresPermissionBeforeReading(t *testing.T) {
	r := &reader{}
	app := fiber.New(fiber.Config{ErrorHandler: func(c fiber.Ctx, err error) error {
		var fe *fiber.Error
		if errors.As(err, &fe) {
			return c.Status(fe.Code).SendString(fe.Message)
		}
		return c.Status(500).SendString(err.Error())
	}})
	app.Get("/x", handlers.Audit(r)) // no actor on the request: ErrUnauthorized
	res, err := app.Test(httptest.NewRequest("GET", "/x", nil))
	if err != nil {
		t.Fatal(err)
	}
	io.Copy(io.Discard, res.Body)
	if res.StatusCode != 401 || r.called {
		t.Fatalf("status %d, reader called %v", res.StatusCode, r.called)
	}
}
