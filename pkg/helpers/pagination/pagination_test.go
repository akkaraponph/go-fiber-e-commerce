package pagination

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v3"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func get(t *testing.T, app *fiber.App, target string) string {
	t.Helper()
	req := httptest.NewRequest("GET", target, nil)
	resp, err := app.Test(req, fiber.TestConfig{Timeout: 0})
	if err != nil {
		t.Fatal(err)
	}
	b, _ := io.ReadAll(resp.Body)
	return string(b)
}

func TestSortExpressionsAreSafeInGeneratedSQL(t *testing.T) {
	db, err := gorm.Open(postgres.New(postgres.Config{DSN: "host=localhost user=test dbname=test"}), &gorm.Config{DryRun: true, DisableAutomaticPing: true})
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		sort, order, want string
	}{
		{"created_at", "asc", `"created_at"`},
		{"updated_at desc", "", `"updated_at" DESC`},
		{"unknown", "ASC", `"id" DESC`},
		{"id; DROP TABLE users;--", "ASC", `"id" DESC`},
		{"id", "DESC; DROP TABLE users", `"id" DESC`},
		{"id DESC, pg_sleep(1)", "", `"id" DESC`},
	}
	for _, tc := range cases {
		t.Run(tc.sort+"/"+tc.order, func(t *testing.T) {
			p := PaginationParams[struct{}]{Sort: tc.sort, Order: tc.order}
			query := db.Table("items").Order(p.GetOrderBy()).Find(&[]struct{}{})
			if query.Error != nil {
				t.Fatal(query.Error)
			}
			if got := query.Statement.SQL.String(); got != "SELECT * FROM \"items\" ORDER BY "+tc.want {
				t.Fatalf("unexpected SQL: %s", got)
			}
		})
	}
	if got := NewOrderBy(SortParams{Sort: "unknown", Order: "ASC", DefaultOrderBy: "id; SELECT 1"}); got != "id DESC" {
		t.Fatalf("unsafe default: %q", got)
	}
}

func TestParamsBaseline(t *testing.T) {
	app := fiber.New()
	app.Get("/items", func(c fiber.Ctx) error {
		p := NewPaginationParams[struct{}](c)
		return c.SendString(fmt.Sprintf("%d|%d|%s|%s|%s", p.Limit, p.Page, p.Sort, p.Order, p.BaseURL))
	})
	cases := map[string]string{
		"/items":                            "10|1|created_at desc||https://example.com/items",
		"/items?limit=5&page=3":             "5|3|created_at desc||https://example.com/items",
		"/items?limit=abc&page=xyz":         "10|1|created_at desc||https://example.com/items",
		"/items?limit=0&page=0":             "10|1|created_at desc||https://example.com/items",
		"/items?limit=-4&page=-2":           "10|1|created_at desc||https://example.com/items",
		"/items?order=asc":                  "10|1|created_at desc||https://example.com/items",
		"/items?sort=name":                  "10|1|name||https://example.com/items",
		"/items?sort=name&order=asc":        "10|1|name|asc|https://example.com/items",
		"/items?sort=name&order=asc&page=2": "10|2|name|asc|https://example.com/items",
	}
	for target, want := range cases {
		req := httptest.NewRequest("GET", target, nil)
		resp, err := app.Test(req, fiber.TestConfig{Timeout: 0})
		if err != nil {
			t.Fatal(err)
		}
		b, _ := io.ReadAll(resp.Body)
		if string(b) != want {
			t.Errorf("%s => %q want %q", target, b, want)
		}
	}
}

func TestAPIEndpointBaseline(t *testing.T) {
	app := fiber.New()
	app.Get("/*", func(c fiber.Ctx) error { return c.SendString(GetAPIEndpoint(c)) })
	for _, tc := range []struct{ url, want string }{
		{"example.com|/a/b", "https://example.com/a/b"},
		// v2 baseline: Hostname() keeps the explicit port; the query is dropped.
		{"example.com:8080|/a/b?x=1&y=2", "https://example.com:8080/a/b"},
	} {
		host, path, _ := strings.Cut(tc.url, "|")
		req := httptest.NewRequest("GET", path, nil)
		req.Host = host
		resp, err := app.Test(req, fiber.TestConfig{Timeout: 0})
		if err != nil {
			t.Fatal(err)
		}
		b, _ := io.ReadAll(resp.Body)
		t.Logf("%s => %s", tc.url, b)
		if string(b) != tc.want {
			t.Errorf("%s => %q want %q", tc.url, b, tc.want)
		}
	}
}

func TestPaginationResponseBaseline(t *testing.T) {
	app := fiber.New()
	app.Get("/empty", func(c fiber.Ctx) error {
		return NewPaginationResponse[int](c, "m", Pagination[[]int]{})
	})
	app.Get("/rows", func(c fiber.Ctx) error {
		return NewPaginationResponse[int](c, "m", Pagination[[]int]{Rows: []int{1, 2}, Total: 2, Page: 1, PageSize: 10, TotalPages: 1})
	})
	var m map[string]any
	if err := json.Unmarshal([]byte(get(t, app, "/empty")), &m); err != nil {
		t.Fatal(err)
	}
	if m["status_message"] != "The process of pagination was success" {
		t.Errorf("empty message %v", m["status_message"])
	}
	if d, ok := m["data"].([]any); !ok || len(d) != 0 {
		t.Errorf("empty data %v", m["data"])
	}
	if err := json.Unmarshal([]byte(get(t, app, "/rows")), &m); err != nil {
		t.Fatal(err)
	}
	if m["status_message"] != "m" || len(m["data"].([]any)) != 2 {
		t.Errorf("rows %v", m)
	}
	t.Logf("rows body keys: %v", m)
}
