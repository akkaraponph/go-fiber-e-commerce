package graphql

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/catalog/domain"
)

type readerFake struct {
	calls         int
	category      uuid.UUID
	limit, offset int
	ctx           context.Context
	rows          []domain.Product
	err           error
	onCall        func(context.Context)
}

func (f *readerFake) Products(ctx context.Context, id uuid.UUID, limit, offset int) ([]domain.Product, error) {
	f.calls++
	if f.onCall != nil {
		f.onCall(ctx)
	}
	f.ctx, f.category, f.limit, f.offset = ctx, id, limit, offset
	return f.rows, f.err
}

type result struct {
	Data   map[string]any `json:"data"`
	Errors []struct {
		Message    string         `json:"message"`
		Extensions map[string]any `json:"extensions"`
	} `json:"errors"`
}

func request(t *testing.T, app *fiber.App, q string, variables map[string]any) (int, result) {
	t.Helper()
	b, err := json.Marshal(map[string]any{"query": q, "variables": variables})
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest("POST", "/graphql", bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	res, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	body, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatal(err)
	}
	var out result
	if err := json.Unmarshal(body, &out); err != nil {
		t.Fatalf("invalid json: %s: %v", body, err)
	}
	return res.StatusCode, out
}
func TestProductsGraphQL(t *testing.T) {
	id := uuid.New()
	cat := uuid.New()
	f := &readerFake{rows: []domain.Product{{ID: id, Name: "bag", BasePriceMinor: 1_000_000_000_000}}}
	type key struct{}
	ctx := context.WithValue(context.Background(), key{}, "marker")
	app := fiber.New()
	app.Use(func(c fiber.Ctx) error { c.SetContext(ctx); return c.Next() })
	app.Post("/graphql", Handler(f, nil))
	status, out := request(t, app, `query($cat: ID, $limit: Int, $offset: Int){products(categoryId:$cat,limit:$limit,offset:$offset){id name basePriceMinor}}`, map[string]any{"cat": cat.String(), "limit": 4, "offset": 3})
	if status != 200 || len(out.Errors) != 0 || f.calls != 1 || f.category != cat || f.limit != 4 || f.offset != 3 || f.ctx.Value(key{}) != "marker" {
		t.Fatalf("response=%+v calls=%+v status=%d", out, f, status)
	}
	product := out.Data["products"].([]any)[0].(map[string]any)
	if product["id"] != id.String() || product["name"] != "bag" || product["basePriceMinor"] != "1000000000000" {
		t.Fatalf("product %v", product)
	}
	f.rows = nil
	_, out = request(t, app, `{products{id}}`, nil)
	if len(out.Errors) != 0 || f.limit != 20 || f.offset != 0 || f.category != uuid.Nil || len(out.Data["products"].([]any)) != 0 {
		t.Fatalf("defaults: %+v %+v", out, f)
	}
}
func TestInvalidGraphQLNeverCallsReader(t *testing.T) {
	cases := []struct {
		name, q string
		vars    map[string]any
	}{
		{"empty ID", `{products(categoryId:"",limit:1){id}}`, nil}, {"zero ID", `{products(categoryId:"00000000-0000-0000-0000-000000000000",limit:1){id}}`, nil},
		{"negative limit", `{products(limit:-1){id}}`, nil}, {"negative offset", `{products(offset:-1){id}}`, nil}, {"null limit", `{products(limit:null){id}}`, nil}, {"null offset", `{products(offset:null){id}}`, nil}, {"too many", `{products(limit:101){id}}`, nil},
		{"invalid variable", `query($n:Int){products(limit:$n){id}}`, map[string]any{"n": "bad"}}, {"unknown field", `{products{nonexistent}}`, nil},
		{"excess complexity", `{products(limit:100){id name basePriceMinor} a:products(limit:100){id name basePriceMinor} b:products(limit:100){id name basePriceMinor} c:products(limit:100){id name basePriceMinor}}`, nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f := &readerFake{}
			a := fiber.New()
			a.Post("/graphql", Handler(f, nil))
			_, out := request(t, a, tc.q, tc.vars)
			want := "BAD_USER_INPUT"
			if tc.name == "excess complexity" {
				want = "COMPLEXITY_LIMIT_EXCEEDED"
			}
			if len(out.Errors) == 0 || f.calls != 0 || out.Errors[0].Extensions["code"] != want {
				t.Fatalf("errors=%+v calls=%d", out.Errors, f.calls)
			}
		})
	}
}
func TestApplicationErrorIsMasked(t *testing.T) {
	f := &readerFake{err: errors.New("private SQL data")}
	a := fiber.New()
	a.Post("/graphql", Handler(f, nil))
	_, out := request(t, a, `{products{id}}`, nil)
	if f.calls != 1 || len(out.Errors) != 1 || strings.Contains(out.Errors[0].Message, "SQL") || out.Errors[0].Extensions["code"] != "INTERNAL" {
		t.Fatalf("result %+v", out)
	}
}
func TestContextCancellationStopsExecution(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	f := &readerFake{}
	a := fiber.New()
	a.Use(func(c fiber.Ctx) error { c.SetContext(ctx); return c.Next() })
	a.Post("/graphql", Handler(f, nil))
	request(t, a, `{products{id}}`, nil)
	if f.calls != 0 {
		t.Fatalf("cancelled request called reader: calls=%d", f.calls)
	}
}

func TestMalformedAndOversizedRequests(t *testing.T) {
	f := &readerFake{}
	a := fiber.New()
	a.Post("/graphql", Handler(f, nil))
	for _, tc := range []struct {
		name, body string
		want       int
	}{
		{"malformed JSON", `{`, 400}, {"too large", strings.Repeat("x", maxBodyBytes+1), 413},
	} {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest("POST", "/graphql", strings.NewReader(tc.body))
			req.Header.Set("Content-Type", "application/json")
			res, err := a.Test(req)
			if err != nil {
				t.Fatal(err)
			}
			defer res.Body.Close()
			if res.StatusCode != tc.want || f.calls != 0 {
				t.Fatalf("status=%d calls=%d", res.StatusCode, f.calls)
			}
		})
	}
}

func TestCancellationAfterReaderStarts(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	f := &readerFake{}
	f.onCall = func(got context.Context) {
		cancel()
		if !errors.Is(got.Err(), context.Canceled) {
			t.Error("reader context did not receive cancellation")
		}
	}
	a := fiber.New()
	a.Use(func(c fiber.Ctx) error { c.SetContext(ctx); return c.Next() })
	a.Post("/graphql", Handler(f, nil))
	request(t, a, `{products{id}}`, nil)
	if f.calls != 1 {
		t.Fatalf("reader calls=%d", f.calls)
	}
}

func TestNullCategoryIsUnfiltered(t *testing.T) {
	f := &readerFake{}
	a := fiber.New()
	a.Post("/graphql", Handler(f, nil))
	_, out := request(t, a, `{products(categoryId:null){id}}`, nil)
	if len(out.Errors) != 0 || f.calls != 1 || f.category != uuid.Nil {
		t.Fatalf("response=%+v reader=%+v", out, f)
	}
}

func TestPanicIsInternalAndMasked(t *testing.T) {
	f := &readerFake{onCall: func(context.Context) { panic("secret panic detail") }}
	a := fiber.New()
	a.Post("/graphql", Handler(f, nil))
	_, out := request(t, a, `{products{id}}`, nil)
	if len(out.Errors) != 1 || out.Errors[0].Extensions["code"] != "INTERNAL" || strings.Contains(out.Errors[0].Message, "secret") {
		t.Fatalf("panic response %+v", out)
	}
}

func TestDisconnectedClientWorkStopsAtDeadline(t *testing.T) {
	started := make(chan struct{})
	ended := make(chan error, 1)
	app := fiber.New()
	app.Use(func(c fiber.Ctx) error {
		ctx, cancel := context.WithTimeout(c.Context(), time.Second)
		defer cancel()
		c.SetContext(ctx)
		return c.Next()
	})
	app.Post("/graphql", Handler(&readerFake{onCall: func(ctx context.Context) {
		close(started)
		<-ctx.Done()
		ended <- ctx.Err()
	}}, nil))

	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	server := make(chan error, 1)
	go func() {
		server <- app.Listener(listener, fiber.ListenConfig{DisableStartupMessage: true})
	}()
	t.Cleanup(func() {
		if err := app.ShutdownWithTimeout(2 * time.Second); err != nil {
			t.Error(err)
		}
		select {
		case err := <-server:
			if err != nil {
				t.Error(err)
			}
		case <-time.After(2 * time.Second):
			t.Error("server did not stop")
		}
	})
	conn, err := net.DialTimeout("tcp4", listener.Addr().String(), time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	req := httptest.NewRequest("POST", "/graphql", strings.NewReader(`{"query":"{products{id}}"}`))
	req.Header.Set("Content-Type", "application/json")
	if err := req.Write(conn); err != nil {
		t.Fatal(err)
	}
	select {
	case <-started:
	case <-time.After(3 * time.Second):
		t.Fatal("resolver did not start")
	}
	if err := conn.Close(); err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-ended:
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("resolver ended with %v", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("resolver outlived its deadline")
	}
}
