package order_test

import (
	"encoding/json"
	"io"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/refactorroom/go-fiber-e-commerce/internal/adapters/http/middleware"
	"github.com/refactorroom/go-fiber-e-commerce/internal/adapters/http/server"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/storefront/order"
	shoppingcart "github.com/refactorroom/go-fiber-e-commerce/internal/modules/storefront/shopping_cart"
	"github.com/refactorroom/go-fiber-e-commerce/internal/platform/database/postgres"
	"github.com/refactorroom/go-fiber-e-commerce/internal/platform/database/postgres/transactor"
	pgdriver "gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// End-to-end through HTTP, services and GORM repositories. Needs a disposable
// Postgres: TEST_DB_URL=postgres://... go test ./internal/modules/...
func newApp(t *testing.T) *fiber.App {
	t.Helper()
	url := os.Getenv("TEST_DB_URL")
	if url == "" {
		t.Skip("TEST_DB_URL not set")
	}
	db, err := gorm.Open(pgdriver.Open(url), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.Exec(`CREATE EXTENSION IF NOT EXISTS "uuid-ossp"`).Error; err != nil {
		t.Fatal(err)
	}
	for _, migrate := range []func(*gorm.DB) error{shoppingcart.Migrate, order.Migrate} {
		if err := migrate(db); err != nil {
			t.Fatal(err)
		}
	}
	app := fiber.New(fiber.Config{ErrorHandler: server.ErrorHandler})
	v1 := app.Group("/v1")
	v1.Use(middleware.DevAuth())
	store := postgres.Store{DB: db}
	order.Register(v1, store, transactor.Store{Store: store}, shoppingcart.Register(v1, store))
	return app
}

type client struct {
	t    *testing.T
	app  *fiber.App
	user string
}

func (c client) do(method, path, body string) (int, map[string]any) {
	c.t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-User-ID", c.user)
	resp, err := c.app.Test(req)
	if err != nil {
		c.t.Fatal(err)
	}
	b, _ := io.ReadAll(resp.Body)
	var out map[string]any
	_ = json.Unmarshal(b, &out)
	return resp.StatusCode, out
}

func (c client) newCart() string {
	c.t.Helper()
	code, cart := c.do("POST", "/v1/carts/", "")
	if code != 201 {
		c.t.Fatalf("create cart: %d %v", code, cart)
	}
	return cart["id"].(string)
}

func (c client) addItem(cart, product string, qty, price int) {
	c.t.Helper()
	body := `{"product_id":"` + product + `","quantity":` + itoa(qty) + `,"unit_price_minor":` + itoa(price) + `}`
	if code, r := c.do("POST", "/v1/carts/"+cart+"/items", body); code != 201 {
		c.t.Fatalf("add item: %d %v", code, r)
	}
}

func itoa(n int) string { b, _ := json.Marshal(n); return string(b) }

func TestCheckoutFlow(t *testing.T) {
	app := newApp(t)
	me := client{t, app, uuid.NewString()}
	other := client{t, app, uuid.NewString()}

	cart := me.newCart()
	p1, p2 := uuid.NewString(), uuid.NewString()
	me.addItem(cart, p1, 2, 150)
	me.addItem(cart, p1, 1, 150) // merges into one line of 3
	me.addItem(cart, p2, 1, 5)

	code, o := me.do("POST", "/v1/orders/checkout", "")
	if code != 201 {
		t.Fatalf("checkout: %d %v", code, o)
	}
	if o["total_amount"].(float64) != 455 || len(o["items"].([]any)) != 2 || o["status"] != "pending" {
		t.Fatalf("order = %v", o)
	}
	id := o["id"].(string)

	if _, c := me.do("GET", "/v1/carts/"+cart, ""); c["status"] != "completed" {
		t.Fatalf("cart should be completed: %v", c)
	}
	if code, _ := me.do("POST", "/v1/carts/"+cart+"/items", `{"product_id":"`+p1+`","quantity":1}`); code != 409 {
		t.Fatalf("add to completed cart = %d, want 409", code)
	}
	if code, _ := me.do("POST", "/v1/orders/checkout", ""); code != 422 {
		t.Fatalf("second checkout = %d, want 422 (no active cart)", code)
	}

	// ownership
	if code, _ := other.do("GET", "/v1/orders/"+id, ""); code != 404 {
		t.Fatalf("other user get = %d, want 404", code)
	}
	if code, _ := other.do("GET", "/v1/carts/"+cart, ""); code != 404 {
		t.Fatalf("other user cart get = %d, want 404", code)
	}
	if code, _ := other.do("POST", "/v1/orders/"+id+"/cancel", ""); code != 404 {
		t.Fatalf("other user cancel = %d, want 404", code)
	}
	_, list := other.do("GET", "/v1/orders/", "")
	if list["total"].(float64) != 0 {
		t.Fatalf("other user sees orders: %v", list)
	}
	_, mine := me.do("GET", "/v1/orders/", "")
	if mine["total"].(float64) != 1 {
		t.Fatalf("my orders: %v", mine)
	}

	// cancel once, then conflict
	if code, r := me.do("POST", "/v1/orders/"+id+"/cancel", ""); code != 200 || r["status"] != "cancelled" {
		t.Fatalf("cancel = %d %v", code, r)
	}
	if code, _ := me.do("POST", "/v1/orders/"+id+"/cancel", ""); code != 409 {
		t.Fatalf("second cancel = %d, want 409", code)
	}
}

func TestEmptyCartCheckoutRollsBackCartCompletion(t *testing.T) {
	app := newApp(t)
	me := client{t, app, uuid.NewString()}
	cart := me.newCart()
	if code, _ := me.do("POST", "/v1/orders/checkout", ""); code != 422 {
		t.Fatalf("checkout empty = %d, want 422", code)
	}
	if _, c := me.do("GET", "/v1/carts/"+cart, ""); c["status"] != "active" {
		t.Fatalf("empty-cart checkout must roll back; cart = %v", c)
	}
	me.addItem(cart, uuid.NewString(), 1, 10) // still usable
	if code, _ := me.do("POST", "/v1/orders/checkout", ""); code != 201 {
		t.Fatalf("checkout after adding item = %d", code)
	}
}

func TestConcurrentCheckoutCreatesOneOrder(t *testing.T) {
	app := newApp(t)
	me := client{t, app, uuid.NewString()}
	cart := me.newCart()
	me.addItem(cart, uuid.NewString(), 1, 10)

	var mu sync.Mutex
	codes := map[int]int{}
	var wg sync.WaitGroup
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			code, _ := me.do("POST", "/v1/orders/checkout", "")
			mu.Lock()
			codes[code]++
			mu.Unlock()
		}()
	}
	wg.Wait()
	if codes[201] != 1 || codes[422] != 3 {
		t.Fatalf("status counts = %v, want one 201 and three 422", codes)
	}
	if _, mine := me.do("GET", "/v1/orders/", ""); mine["total"].(float64) != 1 {
		t.Fatalf("orders = %v", mine)
	}
}
