package routers_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/refactorroom/go-fiber-e-commerce/internal/adapters/http/middleware"
	"github.com/refactorroom/go-fiber-e-commerce/internal/adapters/http/route"
	"github.com/refactorroom/go-fiber-e-commerce/internal/adapters/http/routers"
	commerce "github.com/refactorroom/go-fiber-e-commerce/internal/application/domain/commerce"
)

type reader struct {
	calls         int
	limit, offset int
}

func (r *reader) AuditEntries(_ context.Context, limit, offset int) ([]commerce.AuditEntry, error) {
	r.calls++
	r.limit, r.offset = limit, offset
	return []commerce.AuditEntry{{AuditEvent: commerce.AuditEvent{ID: uuid.New(), EntityType: "e", EntityID: uuid.New(),
		Action: "a", UserID: uuid.New(), Description: "d"}}}, nil
}

func newApp(r *reader) *fiber.App {
	app := fiber.New()
	app.Use(func(c fiber.Ctx) error {
		switch c.Get("X-Test") {
		case "audit":
			middleware.SetActor(c, commerce.Actor{ID: uuid.New(), Permissions: map[string]bool{commerce.ReadAudit: true}})
		case "plain":
			middleware.SetActor(c, commerce.Actor{ID: uuid.New()})
		}
		return c.Next()
	})
	route.Mount(app, routers.Audit(r))
	return app
}

func get(t *testing.T, app *fiber.App, path, as string) (int, []byte) {
	t.Helper()
	req := httptest.NewRequest("GET", path, nil)
	if as != "" {
		req.Header.Set("X-Test", as)
	}
	res, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	body, _ := io.ReadAll(res.Body)
	return res.StatusCode, body
}

func TestAuditRouteAuthorization(t *testing.T) {
	for _, tc := range []struct {
		name, as string
		status   int
	}{{"no identity", "", 401}, {"missing audit:read", "plain", 403}} {
		t.Run(tc.name, func(t *testing.T) {
			r := &reader{}
			if status, _ := get(t, newApp(r), "/admin/audit", tc.as); status != tc.status || r.calls != 0 {
				t.Fatalf("status = %d, reader calls = %d; want %d and 0", status, r.calls, tc.status)
			}
		})
	}
}

func TestAuditRoutePagingAndJSON(t *testing.T) {
	for path, want := range map[string][2]int{
		"/admin/audit?limit=5&offset=10": {5, 10},
		"/admin/audit?limit=500":         {20, 0},
		"/admin/audit":                   {20, 0},
	} {
		r := &reader{}
		status, body := get(t, newApp(r), path, "audit")
		if status != 200 || r.limit != want[0] || r.offset != want[1] {
			t.Fatalf("%s: status %d, limit/offset %d/%d, want %v", path, status, r.limit, r.offset, want)
		}
		var rows []map[string]any
		if err := json.Unmarshal(body, &rows); err != nil || len(rows) != 1 {
			t.Fatalf("body %s: %v", body, err)
		}
		for _, k := range []string{"id", "entity_type", "entity_id", "action", "user_id", "description", "timestamp"} {
			if _, ok := rows[0][k]; !ok {
				t.Fatalf("missing JSON key %q in %v", k, rows[0])
			}
		}
	}
}
