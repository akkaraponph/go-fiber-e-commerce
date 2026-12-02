package app_test

import (
	"strings"
	"testing"
	"time"
)

func TestGraphQLCatalogAndRESTCompatibility(t *testing.T) {
	_, _, anon := setup(t)
	admin := client{app: anon.app, token: login(t, anon, "admin").AccessToken}
	id := catalogItem(t, admin, 2)
	rest := response[[]requestData](t, anon, "GET", "/v1/products", nil, 200)
	if len(rest) != 1 || rest[0]["id"] != id || rest[0]["base_price_minor"] != float64(1000) {
		t.Fatalf("REST product: %v", rest)
	}
	out := response[requestData](t, anon, "POST", "/v1/graphql", requestData{"query": "{ products(limit: 20, offset: 0) { id name basePriceMinor } }"}, 200)
	data, ok := out["data"].(map[string]any)
	if !ok {
		t.Fatalf("GraphQL response: %v", out)
	}
	products, ok := data["products"].([]any)
	if !ok || len(products) != 1 {
		t.Fatalf("products: %v", data)
	}
	product := products[0].(map[string]any)
	if product["id"] != id || product["name"] != "Canvas backpack" || product["basePriceMinor"] != "1000" {
		t.Fatalf("GraphQL product: %v", product)
	}
	bad := client{app: anon.app, token: "invalid"}
	code, _, err := bad.request("POST", "/v1/graphql", requestData{"query": "{products{id}}"})
	if err != nil || code != 401 {
		t.Fatalf("invalid bearer: %d %v", code, err)
	}
	code, body, err := anon.request("POST", "/v1/graphql", requestData{"query": "{products{badField}}"})
	if err != nil || code != 422 || !strings.Contains(string(body), "errors") {
		t.Fatalf("invalid query: %d %s %v", code, body, err)
	}
}

func TestGraphQLDatabaseFailureIsMasked(t *testing.T) {
	db, _, anon := setup(t)
	conn, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	if err = conn.Close(); err != nil {
		t.Fatal(err)
	}
	out := response[requestData](t, anon, "POST", "/v1/graphql", requestData{"query": "{products{id}}"}, 200)
	errorsList, ok := out["errors"].([]any)
	if !ok || len(errorsList) != 1 {
		t.Fatalf("errors: %v", out)
	}
	item := errorsList[0].(map[string]any)
	ext := item["extensions"].(map[string]any)
	if item["message"] != "internal server error" || ext["code"] != "INTERNAL" {
		t.Fatalf("unsafe error: %v", item)
	}
}

type checkoutGraphQLResponse struct {
	Data struct {
		Checkout *struct {
			ID            string
			Status        string
			SubtotalMinor string
			DiscountMinor string
			TotalMinor    string
		}
	}
	Errors []struct {
		Message    string
		Extensions struct{ Code string }
	}
}

const checkoutMutation = `mutation($coupon: String) { checkout(couponCode: $coupon) { id status subtotalMinor discountMinor totalMinor } }`

func assertGraphQLCheckoutError(t *testing.T, out checkoutGraphQLResponse, code string) {
	t.Helper()
	if out.Data.Checkout != nil || len(out.Errors) != 1 || out.Errors[0].Extensions.Code != code {
		t.Fatalf("checkout returned %+v, want %s", out, code)
	}
}

func TestGraphQLCheckoutUsesStorefront(t *testing.T) {
	db, _, anon := setup(t)
	account, buyer := createUser(t, anon, "buyer")
	_, other := createUser(t, anon, "other")
	admin := client{app: anon.app, token: login(t, anon, "admin").AccessToken}
	product := catalogItem(t, admin, 2)
	now := time.Now()
	response[requestData](t, admin, "POST", "/v1/admin/coupons", requestData{
		"code": "LEARN10", "discount_type": "percent", "discount_value": 10,
		"start_date": now.Add(-time.Hour), "end_date": now.Add(time.Hour),
	}, 201)
	cart := response[requestData](t, buyer, "POST", "/v1/carts", nil, 201)["id"].(string)
	response[requestData](t, buyer, "POST", "/v1/carts/"+cart+"/items", requestData{"product_id": product, "quantity": 1}, 201)
	requestFor := func(coupon string) requestData {
		return requestData{"query": checkoutMutation, "variables": requestData{"coupon": coupon}}
	}

	assertGraphQLCheckoutError(t, response[checkoutGraphQLResponse](t, anon, "POST", "/v1/graphql", requestFor("LEARN10"), 200), "UNAUTHENTICATED")
	assertGraphQLCheckoutError(t, response[checkoutGraphQLResponse](t, other, "POST", "/v1/graphql", requestFor("LEARN10"), 200), "CART_EMPTY")
	assertGraphQLCheckoutError(t, response[checkoutGraphQLResponse](t, buyer, "POST", "/v1/graphql", requestFor("UNKNOWN"), 200), "BAD_USER_INPUT")

	out := response[checkoutGraphQLResponse](t, buyer, "POST", "/v1/graphql", requestFor("LEARN10"), 200)
	order := out.Data.Checkout
	if len(out.Errors) != 0 || order == nil || order.ID == "" || order.Status != "pending" ||
		order.SubtotalMinor != "1000" || order.DiscountMinor != "100" || order.TotalMinor != "900" {
		t.Fatalf("checkout response %+v, order %+v", out, order)
	}
	rest := response[requestData](t, buyer, "GET", "/v1/orders/"+order.ID, nil, 200)
	if rest["id"] != order.ID || rest["created_by"] != account.ID.String() || rest["total_amount"] != float64(900) {
		t.Fatalf("REST order %+v", rest)
	}
	var stock int
	if err := db.Raw("SELECT quantity FROM inventories WHERE product_id=?", product).Scan(&stock).Error; err != nil || stock != 1 {
		t.Fatalf("remaining stock=%d, error=%v", stock, err)
	}
	assertCheckoutError(t, buyer, "/v1/orders/checkout", 422, "no active cart")
}
