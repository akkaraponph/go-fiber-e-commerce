package configs

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v3"
)

func newTestApp() *fiber.App {
	app := NewFiberHTTPService(&FiberHttpServiceParams{Port: "0"})
	app.Post("/echo", func(c fiber.Ctx) error { return c.SendString("reached") })
	app.Get("/ok", func(c fiber.Ctx) error { return c.SendString("reached") })
	return app
}

func do(t *testing.T, app *fiber.App, req *http.Request) *http.Response {
	t.Helper()
	resp, err := app.Test(req, fiber.TestConfig{Timeout: 0})
	if err != nil {
		t.Fatalf("app.Test: %v", err)
	}
	return resp
}

func TestCORSBaseline(t *testing.T) {
	app := newTestApp()

	t.Run("no origin", func(t *testing.T) {
		resp := do(t, app, httptest.NewRequest("GET", "/ok", nil))
		if resp.StatusCode != 200 {
			t.Fatalf("status %d", resp.StatusCode)
		}
		t.Logf("no-origin ACAO=%q", resp.Header.Get("Access-Control-Allow-Origin"))
		// D1 DIFFERENCE (accepted: v3 behavior): Fiber v2 emitted no ACAO header when the request
		// had no Origin; v3 emits "*". Pinned here so any further drift is caught.
		if got := resp.Header.Get("Access-Control-Allow-Origin"); got != "*" {
			t.Errorf("ACAO=%q want * (v3 observed; v2 baseline was empty)", got)
		}
	})

	t.Run("cross origin", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/ok", nil)
		req.Header.Set("Origin", "https://example.com")
		resp := do(t, app, req)
		if got := resp.Header.Get("Access-Control-Allow-Origin"); got != "*" {
			t.Errorf("ACAO=%q want *", got)
		}
	})

	for _, m := range []string{"GET", "POST", "HEAD", "PUT", "DELETE", "PATCH", "OPTIONS", "TRACE"} {
		t.Run("preflight "+m, func(t *testing.T) {
			req := httptest.NewRequest("OPTIONS", "/ok", nil)
			req.Header.Set("Origin", "https://example.com")
			req.Header.Set("Access-Control-Request-Method", m)
			req.Header.Set("Access-Control-Request-Headers", "X-Custom")
			resp := do(t, app, req)
			t.Logf("preflight %s: status=%d ACAO=%q ACAM=%q ACAH=%q", m, resp.StatusCode,
				resp.Header.Get("Access-Control-Allow-Origin"),
				resp.Header.Get("Access-Control-Allow-Methods"),
				resp.Header.Get("Access-Control-Allow-Headers"))
			if resp.StatusCode != 204 {
				t.Errorf("status %d want 204", resp.StatusCode)
			}
			if got := resp.Header.Get("Access-Control-Allow-Origin"); got != "*" {
				t.Errorf("ACAO=%q", got)
			}
			// Same method set as the v2 baseline ("GET,POST,..."); v3 separates with ", " (D1: whitespace only).
			if got := resp.Header.Get("Access-Control-Allow-Methods"); got != "GET, POST, HEAD, PUT, DELETE, PATCH" {
				t.Errorf("ACAM=%q", got)
			}
		})
	}
}

func TestUnmatchedRoute(t *testing.T) {
	app := newTestApp()
	resp := do(t, app, httptest.NewRequest("GET", "/v1/nothing", nil))
	b, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != 404 {
		t.Errorf("status %d want 404", resp.StatusCode)
	}
	// Errors are rendered by ErrorHandler as JSON (was plain "Not Found" with the default handler).
	if string(b) != `{"error":{"code":404,"message":"Not Found"}}` {
		t.Errorf("404 body=%q", b)
	}
}

func TestBodyLimitBoundary(t *testing.T) {
	app := newTestApp()
	const limit = 200 * 1024 * 1024
	cases := []struct {
		name string
		size int
		want int
	}{
		{"below", limit - 1, 200},
		{"at", limit, 200},
		// v2 and v3: app.Test surfaces the rejection as an error; handler is not reached.
		{"above", limit + 1, 413},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest("POST", "/echo", bytes.NewReader(make([]byte, tc.size)))
			req.Header.Set("Content-Type", "application/octet-stream")
			if tc.want == 413 {
				if _, err := app.Test(req, fiber.TestConfig{Timeout: 0}); err == nil || !strings.Contains(err.Error(), "body size exceeds the given limit") {
					t.Errorf("want body-limit error, got %v", err)
				}
				return
			}
			resp := do(t, app, req)
			b, _ := io.ReadAll(resp.Body)
			if resp.StatusCode != tc.want {
				t.Errorf("status %d want %d (body %q)", resp.StatusCode, tc.want, b)
			}
			if tc.want == 200 && string(b) != "reached" {
				t.Errorf("handler not reached: %q", b)
			}
			if tc.want != 200 && string(b) == "reached" {
				t.Errorf("handler reached despite limit")
			}
		})
	}
}
