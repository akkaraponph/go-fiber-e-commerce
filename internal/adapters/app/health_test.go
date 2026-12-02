package app_test

import (
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/refactorroom/go-fiber-e-commerce/internal/adapters/accounts"
	"github.com/refactorroom/go-fiber-e-commerce/internal/adapters/app"
	pgdriver "gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func TestHealthReportsUnavailableWhenDatabaseDown(t *testing.T) {
	db, err := gorm.Open(pgdriver.Open("postgres://nobody@127.0.0.1:1/none?sslmode=disable&connect_timeout=1"),
		&gorm.Config{DisableAutomaticPing: true})
	if err != nil {
		t.Fatal(err)
	}
	infra := app.NewInfra(db)
	identity, err := accounts.New(infra.Store, infra.Transactor, infra.Audit, accounts.Options{JWTSigningKey: "MDEyMzQ1Njc4OWFiY2RlZjAxMjM0NTY3ODlhYmNkZWY="})
	if err != nil {
		t.Fatal(err)
	}
	server := fiber.New()
	app.Register(server, infra, identity)
	res, err := server.Test(httptest.NewRequest("GET", "/health", nil))
	if err != nil {
		t.Fatal(err)
	}
	if res.StatusCode != 503 {
		t.Fatalf("status = %d, want 503", res.StatusCode)
	}
}
