package route_test

import (
	"io"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/refactorroom/go-fiber-e-commerce/internal/adapters/http/route"
)

func say(s string) fiber.Handler { return func(c fiber.Ctx) error { return c.SendString(s) } }

func get(t *testing.T, app *fiber.App, path string) (int, string) {
	t.Helper()
	res, err := app.Test(httptest.NewRequest("GET", path, nil))
	if err != nil {
		t.Fatal(err)
	}
	b, _ := io.ReadAll(res.Body)
	return res.StatusCode, string(b)
}

func TestMountRegistersInOrder(t *testing.T) {
	app := fiber.New()
	route.Mount(app, route.Group{Prefix: "/carts", Routes: []route.Route{
		{Method: "GET", Path: "/active", Handler: say("active")},
		{Method: "GET", Path: "/:id", Handler: say("by-id")},
	}})
	if _, body := get(t, app, "/carts/active"); body != "active" {
		t.Fatalf("static route first: got %q", body)
	}
	rev := fiber.New()
	route.Mount(rev, route.Group{Prefix: "/carts", Routes: []route.Route{
		{Method: "GET", Path: "/:id", Handler: say("by-id")},
		{Method: "GET", Path: "/active", Handler: say("active")},
	}})
	if _, body := get(t, rev, "/carts/active"); body != "by-id" {
		t.Fatalf("order must be significant: got %q", body)
	}
}

func TestGroupMiddlewareCoversUnmatchedPaths(t *testing.T) {
	deny := func(c fiber.Ctx) error { return c.SendStatus(401) }
	app := fiber.New()
	route.Mount(app, route.Group{Prefix: "/a", Middleware: []fiber.Handler{deny}, Routes: []route.Route{
		{Method: "GET", Path: "/x", Handler: say("x")},
	}})
	if status, _ := get(t, app, "/a/zzz"); status != 401 {
		t.Fatalf("unmatched path under group = %d, want 401", status)
	}
	if status, _ := get(t, app, "/b"); status != 404 {
		t.Fatalf("outside group = %d, want 404", status)
	}
}

func TestExecutionOrder(t *testing.T) {
	var seen []string
	mark := func(s string) fiber.Handler {
		return func(c fiber.Ctx) error { seen = append(seen, s); return c.Next() }
	}
	app := fiber.New()
	route.Mount(app, route.Group{Prefix: "/g", Middleware: []fiber.Handler{mark("group")}, Routes: []route.Route{
		{Method: "GET", Path: "/r", Middleware: []fiber.Handler{mark("m1"), mark("m2")},
			Handler: func(c fiber.Ctx) error { seen = append(seen, "handler"); return c.SendString("ok") }},
	}})
	get(t, app, "/g/r")
	if got := strings.Join(seen, ","); got != "group,m1,m2,handler" {
		t.Fatalf("order = %s", got)
	}
}

func TestSlashPathMatchesWithAndWithoutTrailingSlash(t *testing.T) {
	app := fiber.New()
	route.Mount(app, route.Group{Prefix: "/orders", Routes: []route.Route{{Method: "GET", Path: "/", Handler: say("list")}}})
	for _, p := range []string{"/orders", "/orders/"} {
		if status, body := get(t, app, p); status != 200 || body != "list" {
			t.Fatalf("%s = %d %q", p, status, body)
		}
	}
}

func TestEmptyPrefixMountsOnParent(t *testing.T) {
	app := fiber.New()
	route.Mount(app, route.Group{Routes: []route.Route{{Method: "GET", Path: "/health", Handler: say("ok")}}})
	if status, body := get(t, app, "/health"); status != 200 || body != "ok" {
		t.Fatalf("got %d %q", status, body)
	}
}

func TestMalformedTablesPanicNamingTheRoute(t *testing.T) {
	for name, g := range map[string]route.Group{
		"empty method":   {Routes: []route.Route{{Path: "/p", Handler: say("x")}}},
		"unknown method": {Routes: []route.Route{{Method: "TRACE", Path: "/p", Handler: say("x")}}},
		"nil handler":    {Prefix: "/g", Routes: []route.Route{{Method: "GET", Path: "/p"}}},
		"mw no prefix":   {Middleware: []fiber.Handler{say("x")}},
	} {
		t.Run(name, func(t *testing.T) {
			defer func() {
				msg, _ := recover().(string)
				if !strings.HasPrefix(msg, "route:") {
					t.Fatalf("panic = %q", msg)
				}
				if name != "mw no prefix" && !strings.Contains(msg, "/p") {
					t.Fatalf("panic should name the route: %q", msg)
				}
			}()
			route.Mount(fiber.New(), g)
		})
	}
}
