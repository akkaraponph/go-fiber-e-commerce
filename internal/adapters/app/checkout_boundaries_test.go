package app_test

import (
	"encoding/json"
	"sync"
	"testing"
	"time"
)

func TestCheckoutRollsBackAllWritesOnAuditFailure(t *testing.T) {
	t.Run("REST", func(t *testing.T) { checkoutRollsBackOnAuditFailure(t, false) })
	t.Run("GraphQL", func(t *testing.T) { checkoutRollsBackOnAuditFailure(t, true) })
}

func checkoutRollsBackOnAuditFailure(t *testing.T, graphql bool) {
	t.Helper()
	db, _, anon := setup(t)
	_, buyer := createUser(t, anon, "buyer")
	admin := client{app: anon.app, token: login(t, anon, "admin").AccessToken}
	product := catalogItem(t, admin, 2)
	response[requestData](t, admin, "POST", "/v1/admin/coupons", requestData{"code": "ROLLBACK", "discount_type": "percent", "discount_value": 10, "start_date": time.Now().Add(-time.Hour), "end_date": time.Now().Add(time.Hour)}, 201)
	cart := response[requestData](t, buyer, "POST", "/v1/carts", nil, 201)["id"].(string)
	response[requestData](t, buyer, "POST", "/v1/carts/"+cart+"/items", requestData{"product_id": product, "quantity": 1}, 201)
	var beforeAudit int64
	if err := db.Raw("SELECT count(*) FROM change_logs").Scan(&beforeAudit).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Exec(`CREATE FUNCTION fail_order_audit() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN IF NEW.entity_type = 'order' THEN RAISE EXCEPTION 'forced audit failure'; END IF; RETURN NEW; END $$`).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Exec(`CREATE TRIGGER fail_order_audit BEFORE INSERT ON change_logs FOR EACH ROW EXECUTE FUNCTION fail_order_audit()`).Error; err != nil {
		t.Fatal(err)
	}
	if graphql {
		out := response[checkoutGraphQLResponse](t, buyer, "POST", "/v1/graphql",
			requestData{"query": checkoutMutation, "variables": requestData{"coupon": "ROLLBACK"}}, 200)
		assertGraphQLCheckoutError(t, out, "INTERNAL")
		if out.Errors[0].Message != "internal server error" {
			t.Fatalf("unmasked GraphQL error: %+v", out.Errors)
		}
	} else {
		code, _, err := buyer.request("POST", "/v1/orders/checkout", requestData{"coupon_code": "ROLLBACK"})
		if err != nil || code != 500 {
			t.Fatalf("checkout = %d, %v; want 500", code, err)
		}
	}
	var status string
	if err := db.Raw("SELECT status FROM carts WHERE id=?", cart).Scan(&status).Error; err != nil || status != "active" {
		t.Fatalf("cart status = %q, %v", status, err)
	}
	var quantity int64
	if err := db.Raw("SELECT quantity FROM inventories WHERE product_id=?", product).Scan(&quantity).Error; err != nil || quantity != 2 {
		t.Fatalf("inventory = %d, %v", quantity, err)
	}
	for _, table := range []string{"orders", "order_items", "applied_coupons", "shipping_infos"} {
		var count int64
		if err := db.Table(table).Count(&count).Error; err != nil || count != 0 {
			t.Fatalf("%s count = %d, %v", table, count, err)
		}
	}
	var afterAudit int64
	if err := db.Raw("SELECT count(*) FROM change_logs").Scan(&afterAudit).Error; err != nil || afterAudit != beforeAudit {
		t.Fatalf("audit count = %d, want %d, %v", afterAudit, beforeAudit, err)
	}
}

func TestConcurrentCartCheckoutsDoNotOversell(t *testing.T) {
	db, _, anon := setup(t)
	_, a := createUser(t, anon, "buyer")
	_, b := createUser(t, anon, "other")
	admin := client{app: anon.app, token: login(t, anon, "admin").AccessToken}
	product := catalogItem(t, admin, 1)
	carts := make([]string, 0, 2)
	for _, cl := range []client{a, b} {
		cart := response[requestData](t, cl, "POST", "/v1/carts", nil, 201)["id"].(string)
		response[requestData](t, cl, "POST", "/v1/carts/"+cart+"/items", requestData{"product_id": product, "quantity": 1}, 201)
		carts = append(carts, cart)
	}
	var wg sync.WaitGroup
	codes := make(chan int, 2)
	for _, cl := range []client{a, b} {
		wg.Go(func() {
			code, _, err := cl.request("POST", "/v1/orders/checkout", nil)
			if err != nil {
				t.Errorf("checkout: %v", err)
			}
			codes <- code
		})
	}
	wg.Wait()
	close(codes)
	counts := map[int]int{}
	for code := range codes {
		counts[code]++
	}
	if counts[201] != 1 || counts[409] != 1 {
		t.Fatalf("checkout responses %v", counts)
	}
	var quantity, orders, active, completed int64
	for _, q := range []struct {
		sql  string
		dest *int64
		args []any
	}{
		{"SELECT quantity FROM inventories WHERE product_id=?", &quantity, []any{product}},
		{"SELECT count(*) FROM orders", &orders, nil},
		{"SELECT count(*) FROM carts WHERE id IN (?,?) AND status='active'", &active, []any{carts[0], carts[1]}},
		{"SELECT count(*) FROM carts WHERE id IN (?,?) AND status='completed'", &completed, []any{carts[0], carts[1]}},
	} {
		if err := db.Raw(q.sql, q.args...).Scan(q.dest).Error; err != nil {
			t.Fatal(err)
		}
	}
	if quantity != 0 || orders != 1 || active != 1 || completed != 1 {
		t.Fatalf("inventory=%d orders=%d active=%d completed=%d", quantity, orders, active, completed)
	}
}

func TestDuplicateCheckoutAndCancellationPreserveRecords(t *testing.T) {
	db, _, anon := setup(t)
	_, buyer := createUser(t, anon, "buyer")
	admin := client{app: anon.app, token: login(t, anon, "admin").AccessToken}
	product := catalogItem(t, admin, 2)
	cart := response[requestData](t, buyer, "POST", "/v1/carts", nil, 201)["id"].(string)
	response[requestData](t, buyer, "POST", "/v1/carts/"+cart+"/items", requestData{"product_id": product, "quantity": 1}, 201)
	order := response[requestData](t, buyer, "POST", "/v1/orders/checkout", nil, 201)
	assertCheckoutError(t, buyer, "/v1/orders/checkout", 422, "no active cart")
	path := "/v1/orders/" + order["id"].(string) + "/cancel"
	response[requestData](t, buyer, "POST", path, nil, 200)
	assertCheckoutError(t, buyer, path, 409, "invalid order status transition")
	var quantity, orders, cancels int64
	for _, q := range []struct {
		sql  string
		dest *int64
		args []any
	}{
		{"SELECT quantity FROM inventories WHERE product_id=?", &quantity, []any{product}},
		{"SELECT count(*) FROM orders WHERE id=? AND status='cancelled'", &orders, []any{order["id"]}},
		{"SELECT count(*) FROM change_logs WHERE entity_id=? AND action='cancel'", &cancels, []any{order["id"]}},
	} {
		if err := db.Raw(q.sql, q.args...).Scan(q.dest).Error; err != nil {
			t.Fatal(err)
		}
	}
	if quantity != 2 || orders != 1 || cancels != 1 {
		t.Fatalf("inventory=%d cancelled orders=%d cancellation audits=%d", quantity, orders, cancels)
	}
}

func TestRepeatedPaymentReturnsSameRecord(t *testing.T) {
	db, _, anon := setup(t)
	_, buyer := createUser(t, anon, "buyer")
	admin := client{app: anon.app, token: login(t, anon, "admin").AccessToken}
	product := catalogItem(t, admin, 1)
	cart := response[requestData](t, buyer, "POST", "/v1/carts", nil, 201)["id"].(string)
	response[requestData](t, buyer, "POST", "/v1/carts/"+cart+"/items", requestData{"product_id": product, "quantity": 1}, 201)
	order := response[requestData](t, buyer, "POST", "/v1/orders/checkout", nil, 201)
	path := "/v1/orders/" + order["id"].(string) + "/payments"
	first := response[requestData](t, buyer, "POST", path, requestData{"method": "demo"}, 200)
	second := response[requestData](t, buyer, "POST", path, requestData{"method": "demo"}, 200)
	if first["id"] == nil || first["id"] != second["id"] {
		t.Fatalf("payments differ: %v %v", first, second)
	}
	var payments, audits int64
	if err := db.Raw("SELECT count(*) FROM payments WHERE order_id=?", order["id"]).Scan(&payments).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Raw("SELECT count(*) FROM change_logs WHERE entity_id=? AND action='pay'", order["id"]).Scan(&audits).Error; err != nil {
		t.Fatal(err)
	}
	if payments != 1 || audits != 1 {
		t.Fatalf("payments=%d audits=%d", payments, audits)
	}
}

func assertCheckoutError(t *testing.T, cl client, path string, wantCode int, wantMessage string) {
	t.Helper()
	code, body, err := cl.request("POST", path, nil)
	if err != nil {
		t.Fatal(err)
	}
	var payload struct {
		Error struct {
			Code    int    `json:"code"`
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.Unmarshal(body, &payload); err != nil {
		t.Fatalf("decode error body: %v", err)
	}
	if code != wantCode || payload.Error.Code != wantCode || payload.Error.Message != wantMessage {
		t.Fatalf("response status=%d body=%s", code, body)
	}
}

func TestConcurrentDuplicateCheckoutCreatesOneOrder(t *testing.T) {
	t.Run("REST only", func(t *testing.T) { concurrentDuplicateCheckout(t, false) })
	t.Run("REST and GraphQL", func(t *testing.T) { concurrentDuplicateCheckout(t, true) })
}

func concurrentDuplicateCheckout(t *testing.T, mixed bool) {
	t.Helper()
	db, _, anon := setup(t)
	account, buyer := createUser(t, anon, "buyer")
	admin := client{app: anon.app, token: login(t, anon, "admin").AccessToken}
	product := catalogItem(t, admin, 2)
	cart := response[requestData](t, buyer, "POST", "/v1/carts", nil, 201)["id"].(string)
	response[requestData](t, buyer, "POST", "/v1/carts/"+cart+"/items", requestData{"product_id": product, "quantity": 1}, 201)
	start := make(chan struct{})
	codes := make(chan int, 2)
	var wg sync.WaitGroup
	restCheckout := func() int {
		code, _, err := buyer.request("POST", "/v1/orders/checkout", nil)
		if err != nil {
			t.Errorf("REST checkout: %v", err)
		}
		return code
	}
	secondCheckout := restCheckout
	if mixed {
		secondCheckout = func() int {
			code, body, err := buyer.request("POST", "/v1/graphql", requestData{"query": checkoutMutation})
			var out checkoutGraphQLResponse
			if err != nil || code != 200 || json.Unmarshal(body, &out) != nil {
				t.Errorf("GraphQL checkout: status=%d body=%s error=%v", code, body, err)
				return 0
			}
			if out.Data.Checkout != nil && out.Data.Checkout.ID != "" && len(out.Errors) == 0 {
				return 201
			}
			if out.Data.Checkout == nil && len(out.Errors) == 1 && out.Errors[0].Extensions.Code == "CART_EMPTY" {
				return 422
			}
			t.Errorf("unexpected GraphQL checkout response: %s", body)
			return 0
		}
	}
	for _, checkout := range []func() int{restCheckout, secondCheckout} {
		wg.Go(func() {
			<-start
			codes <- checkout()
		})
	}
	close(start)
	wg.Wait()
	close(codes)
	counts := map[int]int{}
	for code := range codes {
		counts[code]++
	}
	if counts[201] != 1 || counts[422] != 1 {
		t.Fatalf("duplicate checkout responses: %v", counts)
	}
	var orders, quantity int64
	if err := db.Raw("SELECT count(*) FROM orders WHERE created_by=?", account.ID).Scan(&orders).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Raw("SELECT quantity FROM inventories WHERE product_id=?", product).Scan(&quantity).Error; err != nil {
		t.Fatal(err)
	}
	if orders != 1 || quantity != 1 {
		t.Fatalf("orders=%d inventory=%d", orders, quantity)
	}
}
