package app_test

import (
	"strings"
	"testing"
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
