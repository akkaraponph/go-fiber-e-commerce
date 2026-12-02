package repository_test

import (
	"context"
	"os"
	"sync"
	"testing"

	"github.com/google/uuid"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/storefront/shopping_cart/adapter/repository"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/storefront/shopping_cart/adapter/repository/models"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/storefront/shopping_cart/domain"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/storefront/shopping_cart/port"
	"github.com/refactorroom/go-fiber-e-commerce/internal/platform/database/postgres"
	pgdriver "gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// Needs a disposable Postgres: TEST_DB_URL=postgres://... go test ./internal/modules/...
func testDB(t *testing.T) *gorm.DB {
	t.Helper()
	url := os.Getenv("TEST_DB_URL")
	if url == "" {
		t.Skip("TEST_DB_URL not set")
	}
	db, err := gorm.Open(pgdriver.Open(url), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.Exec(`CREATE EXTENSION IF NOT EXISTS "uuid-ossp"`).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&models.CartModel{}, &models.CartItemModel{}); err != nil {
		t.Fatal(err)
	}
	return db
}

func TestAddItemMergesAndIsConcurrencySafe(t *testing.T) {
	repo := repository.NewCartRepository(postgres.Store{DB: testDB(t)})
	ctx := context.Background()
	cart := &domain.Cart{UserID: uuid.New(), Status: "active"}
	if err := repo.Create(ctx, cart); err != nil {
		t.Fatal(err)
	}
	pid := uuid.New()
	var wg sync.WaitGroup
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			it := &domain.CartItem{CartID: cart.ID, ProductID: pid, Quantity: 1, UnitPriceMinor: 3}
			if err := repo.AddItem(ctx, it); err != nil {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
	got, err := repo.FindByID(ctx, cart.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Items) != 1 || got.Items[0].Quantity != 2 {
		t.Fatalf("want one line qty 2, got %+v", got.Items)
	}
	if got.Items[0].VariantID != uuid.Nil {
		t.Fatalf("variant should round-trip as Nil, got %v", got.Items[0].VariantID)
	}
}

func TestAddItemMissingCart(t *testing.T) {
	repo := repository.NewCartRepository(postgres.Store{DB: testDB(t)})
	err := repo.AddItem(context.Background(), &domain.CartItem{CartID: uuid.New(), ProductID: uuid.New(), Quantity: 1})
	if err != port.ErrNotFound {
		t.Fatalf("err = %v", err)
	}
}

func TestAddItemRejectsCompletedCart(t *testing.T) {
	repo := repository.NewCartRepository(postgres.Store{DB: testDB(t)})
	ctx := context.Background()
	user := uuid.New()
	cart := &domain.Cart{UserID: user, Status: domain.StatusActive}
	if err := repo.Create(ctx, cart); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.CheckoutActive(ctx, user); err != nil {
		t.Fatal(err)
	}
	err := repo.AddItem(ctx, &domain.CartItem{CartID: cart.ID, ProductID: uuid.New(), Quantity: 1})
	if err != port.ErrNotActive {
		t.Fatalf("err = %v, want ErrNotActive", err)
	}
}
