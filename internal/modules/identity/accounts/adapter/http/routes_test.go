package http_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/refactorroom/go-fiber-e-commerce/internal/adapters/http/route"
	httpadapter "github.com/refactorroom/go-fiber-e-commerce/internal/modules/identity/accounts/adapter/http"
)

func TestRoutesTable(t *testing.T) {
	groups := httpadapter.New(&fakeUseCases{}).Routes()
	if len(groups) != 3 || groups[0].Prefix != "/auth" || groups[1].Prefix != "/me" || groups[2].Prefix != "/admin" {
		t.Fatalf("groups = %+v", groups)
	}
	// /auth is rate limited (one middleware); /me and /admin require authentication at group level.
	for i, want := range []int{1, 1, 1} {
		if len(groups[i].Middleware) != want {
			t.Fatalf("group %s middleware = %d, want %d", groups[i].Prefix, len(groups[i].Middleware), want)
		}
	}
	var got []string
	total := 0
	for _, g := range groups {
		for _, r := range g.Routes {
			total++
			if g.Prefix == "/auth" {
				got = append(got, fmt.Sprintf("%s %s mw=%d", r.Method, r.Path, len(r.Middleware)))
			}
		}
	}
	want := []string{
		"POST /register mw=0", "POST /login mw=0", "POST /refresh mw=0", "POST /logout mw=1", "POST /login/verify mw=0",
		"POST /oauth/google/start mw=0", "POST /oauth/google/exchange mw=0", "POST /oauth/google/link/start mw=1",
		"POST /oauth/google/link/exchange mw=1", "DELETE /oauth/google/link mw=1",
	}
	if fmt.Sprint(got) != fmt.Sprint(want) || total != 19 {
		t.Fatalf("auth routes %v (total %d)", got, total)
	}
}

func TestAuthGroupIsRateLimited(t *testing.T) {
	app := fiber.New(fiber.Config{ErrorHandler: func(c fiber.Ctx, err error) error {
		if fe, ok := err.(*fiber.Error); ok {
			return c.Status(fe.Code).SendString(fe.Message)
		}
		return c.SendStatus(500)
	}})
	route.Mount(app, httpadapter.New(&fakeUseCases{}).Routes()...)
	var last int
	var msg string
	for i := 0; i < 31; i++ {
		req := httptest.NewRequest(http.MethodPost, "/auth/register", strings.NewReader(`{"email":"a@example.com"}`))
		req.Header.Set("Content-Type", "application/json")
		res, err := app.Test(req)
		if err != nil {
			t.Fatal(err)
		}
		last = res.StatusCode
		b := new(strings.Builder)
		buf := make([]byte, 128)
		n, _ := res.Body.Read(buf)
		b.Write(buf[:n])
		msg = b.String()
	}
	if last != 429 || !strings.Contains(msg, "too many authentication requests") {
		t.Fatalf("31st request: status %d body %q", last, msg)
	}
	// /me is not rate limited by the /auth limiter: it is simply unauthenticated here.
	res, _ := app.Test(httptest.NewRequest("GET", "/me/", nil))
	if res.StatusCode != 401 {
		t.Fatalf("/me without identity = %d, want 401", res.StatusCode)
	}
}

func TestHandlerWithoutRouter(t *testing.T) {
	uc := &fakeUseCases{}
	app := fiber.New()
	app.Post("/x", httpadapter.New(uc).Register)
	req := httptest.NewRequest("POST", "/x", strings.NewReader(`{"email":"a@example.com"}`))
	req.Header.Set("Content-Type", "application/json")
	res, err := app.Test(req)
	if err != nil || res.StatusCode != 201 || uc.calls != 1 {
		t.Fatalf("res %v err %v calls %d", res, err, uc.calls)
	}
}
