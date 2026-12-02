package app_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http/httptest"
	"net/url"
	"os"
	"regexp"
	"sync"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/refactorroom/go-fiber-e-commerce/internal/adapters/app"
	"github.com/refactorroom/go-fiber-e-commerce/internal/adapters/http/server"
	"github.com/refactorroom/go-fiber-e-commerce/internal/application/domain/commerce"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/identity/accounts"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/identity/accounts/adapter/repository"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/identity/accounts/domain"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/identity/accounts/port"
	"github.com/refactorroom/go-fiber-e-commerce/internal/platform/database"
	"github.com/refactorroom/go-fiber-e-commerce/internal/platform/database/postgres"
	"github.com/refactorroom/go-fiber-e-commerce/internal/platform/database/postgres/transactor"
	pgdriver "gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func databaseForTest(t *testing.T) *gorm.DB {
	t.Helper()
	dsn := os.Getenv("TEST_DB_URL")
	if dsn == "" {
		t.Skip("TEST_DB_URL not set")
	}
	parsed, err := url.Parse(dsn)
	if err != nil {
		t.Fatal(err)
	}
	open := func(dsn string) *gorm.DB {
		db, err := gorm.Open(pgdriver.Open(dsn), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
		if err != nil {
			t.Fatal(err)
		}
		conn, err := db.DB()
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { conn.Close() })
		return db
	}
	root := open(dsn)
	name := "store_" + uuid.NewString()[:8]
	if err := root.Exec(`CREATE EXTENSION IF NOT EXISTS "uuid-ossp" WITH SCHEMA public`).Error; err != nil {
		t.Fatal(err)
	}
	if err := root.Exec("CREATE SCHEMA " + name).Error; err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := root.Exec("DROP SCHEMA " + name + " CASCADE").Error; err != nil {
			t.Error(err)
		}
	})
	q := parsed.Query()
	q.Set("search_path", name+",public")
	parsed.RawQuery = q.Encode()
	return open(parsed.String())
}

type requestData map[string]any

type client struct {
	app   *fiber.App
	token string
}

func (cl client) request(method, path string, data any) (int, []byte, error) {
	var b []byte
	var err error
	if data != nil {
		b, err = json.Marshal(data)
		if err != nil {
			return 0, nil, err
		}
	}
	req := httptest.NewRequest(method, path, bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	if cl.token != "" {
		req.Header.Set("Authorization", "Bearer "+cl.token)
	}
	res, err := cl.app.Test(req, fiber.TestConfig{Timeout: 10 * time.Second})
	if err != nil {
		return 0, nil, err
	}
	defer res.Body.Close()
	body, err := io.ReadAll(res.Body)
	return res.StatusCode, body, err
}

func response[T any](t *testing.T, cl client, method, path string, data any, status int) T {
	t.Helper()
	code, body, err := cl.request(method, path, data)
	if err != nil {
		t.Fatal(err)
	}
	if code != status {
		t.Fatalf("%s %s returned %d, want %d: %s", method, path, code, status, body)
	}
	var out T
	if len(body) > 0 {
		if err := json.Unmarshal(body, &out); err != nil {
			t.Fatalf("decode %s: %v (%s)", path, err, body)
		}
	}
	return out
}

func setup(t *testing.T) (*gorm.DB, *accounts.Module, client) {
	t.Helper()
	db := databaseForTest(t)
	for i := 0; i < 2; i++ {
		if err := database.RunMigrations(db, app.Migrations()...); err != nil {
			t.Fatalf("migration %d: %v", i+1, err)
		}
	}
	infra := app.NewInfra(db)
	identity, err := accounts.New(infra.Store, infra.Transactor, infra.Audit, accounts.Options{})
	if err != nil {
		t.Fatal(err)
	}
	err = identity.Service.BootstrapAdmin(context.Background(), port.Registration{
		Email: "admin@example.test", Username: "admin", Password: testPassword})
	if err != nil {
		t.Fatal(err)
	}
	fiberApp := fiber.New(fiber.Config{ErrorHandler: server.ErrorHandler})
	app.Register(fiberApp, infra, identity)
	return db, identity, client{app: fiberApp}
}

const testPassword = "test-shop-password"

func login(t *testing.T, cl client, name string) domain.Grant {
	t.Helper()
	return response[domain.Grant](t, cl, "POST", "/v1/auth/login", requestData{
		"email": name + "@example.test", "password": testPassword,
	}, 200)
}
func createUser(t *testing.T, anon client, name string) (domain.Account, client) {
	t.Helper()
	a := response[domain.Account](t, anon, "POST", "/v1/auth/register", requestData{
		"email": name + "@example.test", "username": name, "password": testPassword,
	}, 201)
	return a, client{app: anon.app, token: login(t, anon, name).AccessToken}
}

func catalogItem(t *testing.T, staff client, stock int) string {
	t.Helper()
	cat := response[requestData](t, staff, "POST", "/v1/categories", requestData{"name": "Learning store"}, 201)["id"]
	return response[requestData](t, staff, "POST", "/v1/products", requestData{
		"name": "Canvas backpack", "category_id": cat, "base_price_minor": 1000, "quantity": stock,
	}, 201)["id"].(string)
}

func TestStorefrontLifecycle(t *testing.T) {
	db, _, anon := setup(t)
	a, buyer := createUser(t, anon, "buyer")
	_, other := createUser(t, anon, "other")
	admin := client{app: anon.app, token: login(t, anon, "admin").AccessToken}
	roles := response[[]requestData](t, admin, "GET", "/v1/admin/roles", nil, 200)
	if len(roles) < 3 {
		t.Fatalf("roles: %v", roles)
	}
	response[requestData](t, buyer, "POST", "/v1/categories", requestData{"name": "Blocked"}, 403)
	product := catalogItem(t, admin, 4)
	variant := response[requestData](t, admin, "POST", "/v1/products/"+product+"/variants", requestData{
		"variant_name": "Color", "variant_value": "Navy", "price_adjustment_minor": 200,
	}, 201)["id"]
	response[requestData](t, admin, "POST", "/v1/products/"+product+"/images", requestData{
		"image_url": "https://example.test/backpack.png", "is_primary": true,
	}, 201)
	response[requestData](t, admin, "POST", "/v1/admin/coupons", requestData{
		"code": "LEARN10", "discount_type": "percent", "discount_value": 10,
		"start_date": time.Now().Add(-time.Hour), "end_date": time.Now().Add(time.Hour),
	}, 201)
	cart := response[requestData](t, buyer, "POST", "/v1/carts", nil, 201)["id"].(string)
	if id := response[requestData](t, buyer, "POST", "/v1/carts", nil, 201)["id"]; id != cart {
		t.Fatalf("different active cart %v", id)
	}
	if id := response[requestData](t, buyer, "GET", "/v1/carts/active", nil, 200)["id"]; id != cart {
		t.Fatalf("different active cart %v", id)
	}
	line := response[requestData](t, buyer, "POST", "/v1/carts/"+cart+"/items", requestData{
		"product_id": product, "variant_id": variant, "quantity": 1, "unit_price_minor": 1,
	}, 201)
	if line["unit_price_minor"] != float64(1200) {
		t.Fatalf("client price accepted: %v", line)
	}
	linePath := "/v1/carts/" + cart + "/items/" + line["id"].(string)
	response[requestData](t, other, "PUT", linePath, requestData{"quantity": 2}, 404)
	response[requestData](t, buyer, "PUT", linePath, requestData{"quantity": 2}, 200)
	checkout := requestData{
		"coupon_code": "learn10", "shipping": requestData{"method": "standard", "address": "1 Test Street", "shipping_cost_minor": 1},
		"billing": requestData{"method": "demo", "address": "1 Test Street", "email": "buyer@example.test", "phone": "5550100"},
	}
	o := response[requestData](t, buyer, "POST", "/v1/orders/checkout", checkout, 201)
	if o["subtotal_minor"] != float64(2400) || o["discount_minor"] != float64(240) || o["total_amount"] != float64(2660) {
		t.Fatalf("checkout totals: %v", o)
	}
	orderPath := "/v1/orders/" + o["id"].(string)
	response[requestData](t, other, "GET", orderPath+"/details", nil, 404)
	response[requestData](t, buyer, "POST", "/v1/orders/checkout", nil, 422)
	response[requestData](t, buyer, "POST", "/v1/products/"+product+"/reviews", requestData{"rating": 5}, 403)
	response[requestData](t, admin, "POST", orderPath+"/ship", requestData{"tracking_number": "TEST1"}, 409)
	p := response[requestData](t, buyer, "POST", orderPath+"/payments", requestData{"method": "demo"}, 200)
	p2 := response[requestData](t, buyer, "POST", orderPath+"/payments", requestData{"method": "demo"}, 200)
	response[requestData](t, buyer, "GET", "/v1/admin/orders?status=paid", nil, 403)
	queue := response[struct{ Rows []requestData }](t, admin, "GET", "/v1/admin/orders?status=paid", nil, 200)
	if len(queue.Rows) != 1 || queue.Rows[0]["id"] != o["id"] {
		t.Fatalf("staff queue: %v", queue)
	}

	if p["amount_minor"] != float64(2660) || p["id"] != p2["id"] {
		t.Fatalf("payments %v and %v", p, p2)
	}
	response[requestData](t, buyer, "POST", orderPath+"/cancel", nil, 409)
	response[requestData](t, buyer, "POST", orderPath+"/ship", requestData{"tracking_number": "TEST1"}, 403)
	response[requestData](t, admin, "POST", orderPath+"/ship", requestData{}, 400)
	response[requestData](t, admin, "POST", orderPath+"/ship", requestData{"tracking_number": "TEST1"}, 200)
	delivered := response[requestData](t, admin, "POST", orderPath+"/deliver", nil, 200)
	if delivered["delivery_date"] == nil {
		t.Fatalf("missing delivery date: %v", delivered)
	}
	d := response[requestData](t, buyer, "GET", orderPath+"/details", nil, 200)
	if d["billing"] == nil || d["shipping"] == nil || d["payment"] == nil {
		t.Fatalf("missing details: %v", d)
	}
	reviewPath := "/v1/products/" + product + "/reviews"
	review := response[requestData](t, buyer, "POST", reviewPath, requestData{"rating": 5, "comment": "Good backpack"}, 201)
	feed := response[[]requestData](t, anon, "GET", reviewPath, nil, 200)
	if len(feed) != 0 {
		t.Fatalf("unmoderated review leaked: %v", feed)
	}
	response[requestData](t, admin, "PUT", "/v1/admin/reviews/product/"+review["id"].(string)+"/status", requestData{"status": "published"}, 200)
	feed = response[[]requestData](t, anon, "GET", reviewPath, nil, 200)
	if len(feed) != 1 {
		t.Fatalf("published feed: %v", feed)
	}
	response[requestData](t, buyer, "POST", orderPath+"/shipping-review", requestData{"rating": 4}, 201)
	response[requestData](t, other, "GET", orderPath+"/shipping-review", nil, 404)
	audits := response[[]requestData](t, admin, "GET", "/v1/admin/audit", nil, 200)
	if len(audits) < 8 || audits[0]["id"] == nil {
		t.Fatalf("audits: %v", audits)
	}
	response[requestData](t, admin, "PUT", "/v1/admin/users/"+a.ID.String()+"/role", requestData{"role_id": "seller"}, 204)
	response[requestData](t, buyer, "POST", "/v1/categories", requestData{"name": "Seller category"}, 201)

	if err := database.RunMigrations(db, app.Migrations()...); err != nil {
		t.Fatalf("migrate populated database: %v", err)
	}
}

func TestStockReservationAndCancellation(t *testing.T) {
	db, _, anon := setup(t)
	_, buyer := createUser(t, anon, "buyer")
	_, other := createUser(t, anon, "other")
	admin := client{app: anon.app, token: login(t, anon, "admin").AccessToken}
	product := catalogItem(t, admin, 1)
	data := requestData{"items": []requestData{{"product_id": product, "quantity": 1}}}
	var wg sync.WaitGroup
	codes := make(chan int, 2)
	for _, cl := range []client{buyer, other} {
		wg.Go(func() {
			code, body, err := cl.request("POST", "/v1/orders", data)
			if err != nil {
				t.Errorf("buy: %v", err)
			}
			if code != 201 && code != 409 {
				t.Errorf("buy returned %d: %s", code, body)
			}
			codes <- code
		})
	}
	wg.Wait()
	close(codes)
	count := map[int]int{}
	for code := range codes {
		count[code]++
	}
	if count[201] != 1 || count[409] != 1 {
		t.Fatalf("stock race: %v", count)
	}
	var quantity int64
	if err := db.Raw("SELECT quantity FROM inventories WHERE product_id=?", product).Scan(&quantity).Error; err != nil || quantity != 0 {
		t.Fatalf("inventory %d: %v", quantity, err)
	}
	cart := response[requestData](t, buyer, "POST", "/v1/carts", nil, 201)["id"].(string)
	response[requestData](t, buyer, "POST", "/v1/carts/"+cart+"/items", requestData{"product_id": product, "quantity": 1}, 201)
	response[requestData](t, buyer, "POST", "/v1/orders/checkout", nil, 409)
	if status := response[requestData](t, buyer, "GET", "/v1/carts/"+cart, nil, 200)["status"]; status != "active" {
		t.Fatalf("failed checkout lost cart: %v", status)
	}
	for _, cl := range []client{buyer, other} {
		page := response[struct{ Rows []requestData }](t, cl, "GET", "/v1/orders", nil, 200)
		for _, row := range page.Rows {
			response[requestData](t, cl, "POST", "/v1/orders/"+row["id"].(string)+"/cancel", nil, 200)
		}
	}
	response[requestData](t, buyer, "POST", "/v1/orders/checkout", nil, 201)
}

type inbox struct{ message domain.Email }

func (i *inbox) Send(_ context.Context, m domain.Email) error { i.message = m; return nil }

func TestAccountsSessionsAndOTP(t *testing.T) {
	db, identity, anon := setup(t)
	a, buyer := createUser(t, anon, "buyer")
	response[requestData](t, anon, "GET", "/v1/me", nil, 401)
	p := response[requestData](t, buyer, "PUT", "/v1/me/profile", requestData{"preferences": requestData{"currency": "THB"}, "date_of_birth": "2000-05-25"}, 200)
	if p["date_of_birth"] != "2000-05-25" || p["user_id"] != a.ID.String() {
		t.Fatalf("profile: %v", p)
	}
	ch := response[domain.Challenge](t, buyer, "POST", "/v1/me/email/verification", nil, 202)
	mb := &inbox{}
	receive := func() string {
		t.Helper()
		ok, err := identity.Service.DeliverOne(context.Background(), mb)
		if !ok || err != nil {
			t.Fatalf("deliver %v %v", ok, err)
		}
		code := regexp.MustCompile(`\b[0-9]{6}\b`).FindString(mb.message.Body)
		if code == "" || mb.message.RecipientEmail != a.Email {
			t.Fatalf("mail mismatch: %v", mb.message)
		}
		return code
	}
	code := receive()
	wrong := "000000"
	if wrong == code {
		wrong = "000001"
	}
	response[requestData](t, buyer, "POST", "/v1/me/email/verify", requestData{"challenge_id": ch.ID, "code": wrong}, 401)
	response[requestData](t, buyer, "POST", "/v1/me/email/verify", requestData{"challenge_id": ch.ID, "code": code}, 204)
	response[requestData](t, buyer, "POST", "/v1/me/email/verify", requestData{"challenge_id": ch.ID, "code": code}, 401)
	response[requestData](t, buyer, "PUT", "/v1/me/two-factor", requestData{"enabled": true, "password": testPassword}, 204)
	grant := response[domain.Grant](t, anon, "POST", "/v1/auth/login", requestData{"email": a.Email, "password": testPassword}, 202)
	if grant.AccessToken != "" || grant.ChallengeID == nil {
		t.Fatalf("login bypassed second factor: %v", grant)
	}
	grant = response[domain.Grant](t, anon, "POST", "/v1/auth/login/verify", requestData{"challenge_id": grant.ChallengeID, "code": receive()}, 200)
	refreshPath := "/v1/auth/refresh"
	rotated := response[domain.Grant](t, anon, "POST", refreshPath, requestData{"refresh_token": grant.RefreshToken}, 200)
	response[requestData](t, anon, "POST", refreshPath, requestData{"refresh_token": grant.RefreshToken}, 401)
	response[requestData](t, client{app: anon.app, token: grant.AccessToken}, "GET", "/v1/me", nil, 401)
	buyer.token = rotated.AccessToken
	response[requestData](t, buyer, "POST", "/v1/auth/logout", requestData{"refresh_token": rotated.RefreshToken}, 204)
	response[requestData](t, buyer, "GET", "/v1/me", nil, 401)
	var count int64
	if err := db.Raw("SELECT count(*) FROM emails WHERE status='sent' AND body=''").Scan(&count).Error; err != nil || count != 2 {
		t.Fatalf("expected two scrubbed emails, count=%d err=%v", count, err)
	}
}

func TestOAuthStateAndTokenPersistence(t *testing.T) {
	db, _, anon := setup(t)
	ctx := context.Background()
	a, _ := createUser(t, anon, "buyer")
	other, _ := createUser(t, anon, "other")
	store := postgres.Store{DB: db}
	repo := repository.OAuth{Store: store, Tx: transactor.Store{Store: store}, ClientID: "test-client", Key: bytes.Repeat([]byte{7}, 32)}
	if err := repo.SaveState(ctx, "state", domain.OAuthState{UserID: &a.ID, Verifier: "verifier", ExpiresAt: time.Now().Add(time.Minute)}); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.TakeState(ctx, "state", &other.ID); err != commerce.ErrMissing {
		t.Fatalf("other user could use a pending state: %v", err)
	}
	s, err := repo.TakeState(ctx, "state", &a.ID)
	if err != nil || s.Verifier != "verifier" {
		t.Fatalf("take state: %+v %v", s, err)
	}
	if _, err := repo.TakeState(ctx, "state", &a.ID); err != commerce.ErrMissing {
		t.Fatalf("state was reusable: %v", err)
	}
	tokens := domain.OAuthTokens{Subject: "google-subject", AccessToken: "raw-access", RefreshToken: "raw-refresh", TokenType: "Bearer", ExpiresIn: 3600}
	if err := repo.SaveLink(ctx, a.ID, tokens, true); err != nil {
		t.Fatal(err)
	}
	if err := repo.SaveLink(ctx, other.ID, tokens, true); err != commerce.ErrConflict {
		t.Fatalf("provider identity linked to two accounts: %v", err)
	}
	if id, err := repo.FindLink(ctx, tokens.Subject); err != nil || id != a.ID {
		t.Fatalf("linked account %s: %v", id, err)
	}
	var at, rt string
	if err := db.Raw("SELECT access_token FROM oauth_access_tokens WHERE user_id=?", a.ID).Scan(&at).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Raw("SELECT refresh_token FROM oauth_refresh_tokens WHERE user_id=?", a.ID).Scan(&rt).Error; err != nil {
		t.Fatal(err)
	}
	if at == "" || rt == "" || at == tokens.AccessToken || rt == tokens.RefreshToken {
		t.Fatal("expected encrypted OAuth tokens")
	}
	if err := repo.Unlink(ctx, a.ID); err != nil {
		t.Fatal(err)
	}
	if err := repo.SaveLink(ctx, a.ID, tokens, false); err != commerce.ErrMissing {
		t.Fatalf("OAuth sign-in recreated an unlinked account: %v", err)
	}
}
