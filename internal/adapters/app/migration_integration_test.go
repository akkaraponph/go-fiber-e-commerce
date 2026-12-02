package app_test

import (
	"context"
	"errors"
	"testing"

	"github.com/refactorroom/go-fiber-e-commerce/internal/adapters/app"
	"github.com/refactorroom/go-fiber-e-commerce/internal/application/domain/commerce"
	"github.com/refactorroom/go-fiber-e-commerce/internal/platform/database"
	"github.com/refactorroom/go-fiber-e-commerce/internal/platform/database/postgres"
	"github.com/refactorroom/go-fiber-e-commerce/internal/platform/tasks/riverqueue"
	"gorm.io/gorm"
)

func TestMigrationPreservesDataAndSeeds(t *testing.T) {
	db := databaseForTest(t)
	steps := app.Migrations()
	ordered := make([]database.Migrator, len(steps))
	for i, step := range steps {
		i, step := i, step
		ordered[i] = func(tx *gorm.DB) error {
			if i > 0 {
				var count int64
				if err := tx.Raw("SELECT count(*) FROM migration_order WHERE step = ?", i).Scan(&count).Error; err != nil {
					return err
				}
				if count != 1 {
					return errors.New("migration steps ran out of order")
				}
			} else if err := tx.Exec("CREATE TABLE IF NOT EXISTS migration_order (step int PRIMARY KEY)").Error; err != nil {
				return err
			}
			if err := step(tx); err != nil {
				return err
			}
			return tx.Exec("INSERT INTO migration_order VALUES (?) ON CONFLICT DO NOTHING", i+1).Error
		}
	}
	if err := database.RunMigrations(db, ordered...); err != nil {
		t.Fatal(err)
	}
	if err := db.Exec("INSERT INTO user_roles (id, role_name) VALUES ('test-role', 'TEST_ROLE')").Error; err != nil {
		t.Fatal(err)
	}
	if err := database.RunMigrations(db, ordered...); err != nil {
		t.Fatal(err)
	}
	var tables, constraints int64
	if err := db.Raw("SELECT count(*) FROM information_schema.tables WHERE table_schema = current_schema() AND table_name IN ('users','orders','carts','products')").Scan(&tables).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Raw("SELECT count(*) FROM pg_constraint WHERE conrelid IN ('users'::regclass, 'carts'::regclass, 'orders'::regclass) AND conname IN ('users_role_fk','carts_user_fk','orders_user_fk')").Scan(&constraints).Error; err != nil {
		t.Fatal(err)
	}
	if tables != 4 || constraints != 3 {
		t.Fatalf("tables=%d constraints=%d, want 4 and 3", tables, constraints)
	}
	var roles, permissions, extra int64
	if err := db.Raw("SELECT count(*) FROM user_roles WHERE id IN ('admin','seller','customer','user')").Scan(&roles).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Raw("SELECT count(*) FROM user_permissions WHERE role_id IN ('admin','seller')").Scan(&permissions).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Raw("SELECT count(*) FROM user_roles WHERE id = 'test-role'").Scan(&extra).Error; err != nil {
		t.Fatal(err)
	}
	if roles != 4 || permissions != 8 || extra != 1 {
		t.Fatalf("roles=%d permissions=%d preserved=%d", roles, permissions, extra)
	}
}

func TestMigrationFailureRollsBack(t *testing.T) {
	db := databaseForTest(t)
	want := errors.New("injected migration failure")
	laterRan := false
	err := database.RunMigrations(db,
		func(tx *gorm.DB) error { return tx.Exec("CREATE TABLE rollback_marker (id int)").Error },
		func(*gorm.DB) error { return want },
		func(*gorm.DB) error { laterRan = true; return nil },
	)
	if !errors.Is(err, want) || laterRan {
		t.Fatalf("error=%v laterRan=%v", err, laterRan)
	}
	var marker, schemaTable *string
	if err := db.Raw("SELECT to_regclass('rollback_marker')::text, to_regclass('user_roles')::text").Row().Scan(&marker, &schemaTable); err != nil {
		t.Fatal(err)
	}
	if marker != nil || schemaTable != nil {
		t.Fatalf("rollback marker=%v schema table=%v", marker, schemaTable)
	}
}

func TestRiverMigrationRollsBackWithLaterFailure(t *testing.T) {
	db := databaseForTest(t)
	want := errors.New("injected failure after River migration")
	err := database.RunMigrations(db, riverqueue.Migrate, func(*gorm.DB) error { return want })
	if !errors.Is(err, want) {
		t.Fatalf("error = %v, want %v", err, want)
	}
	var job, migration *string
	if err := db.Raw("SELECT to_regclass('river_job')::text, to_regclass('river_migration')::text").Row().Scan(&job, &migration); err != nil {
		t.Fatal(err)
	}
	if job != nil || migration != nil {
		t.Fatalf("River tables survived rollback: job=%v migration=%v", job, migration)
	}
}

func TestNestedTransactionRollback(t *testing.T) {
	db := databaseForTest(t)
	if err := db.Exec("CREATE TABLE transaction_marker (id int PRIMARY KEY)").Error; err != nil {
		t.Fatal(err)
	}
	infra := app.NewInfra(db)
	want := errors.New("nested failure")
	err := infra.Transactor.WithinTransaction(context.Background(), func(ctx context.Context) error {
		if err := infra.Store.Exec(ctx, "INSERT INTO transaction_marker VALUES (1)"); err != nil {
			return err
		}
		err := infra.Transactor.WithinTransaction(ctx, func(ctx context.Context) error {
			if err := infra.Store.Exec(ctx, "INSERT INTO transaction_marker VALUES (2)"); err != nil {
				return err
			}
			return want
		})
		if !errors.Is(err, want) {
			return errors.New("nested error not propagated")
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	var count, total int64
	if err := db.Raw("SELECT count(*), COALESCE(sum(id), 0) FROM transaction_marker").Row().Scan(&count, &total); err != nil {
		t.Fatal(err)
	}
	if count != 1 || total != 1 {
		t.Fatalf("count=%d sum=%d, want 1,1", count, total)
	}
}

func TestQueryHelpersOnMissingRows(t *testing.T) {
	db := databaseForTest(t)
	if err := db.Exec("CREATE TABLE query_marker (id int PRIMARY KEY)").Error; err != nil {
		t.Fatal(err)
	}
	store := postgres.Store{DB: db}
	ctx := context.Background()
	if _, err := postgres.One[int](store, ctx, "SELECT id FROM query_marker WHERE id = ?", 1); !errors.Is(err, commerce.ErrMissing) {
		t.Fatalf("One error = %v, want missing", err)
	}
	rows, err := postgres.Many[int](store, ctx, "SELECT id FROM query_marker")
	if err != nil || rows == nil || len(rows) != 0 {
		t.Fatalf("Many = %v, %v, want non-nil empty slice", rows, err)
	}
	if err := store.Change(ctx, "UPDATE query_marker SET id = 2 WHERE id = 1"); !errors.Is(err, commerce.ErrMissing) {
		t.Fatalf("Change error = %v, want missing", err)
	}
	if err := store.Exec(ctx, "DELETE FROM query_marker WHERE id = 1"); err != nil {
		t.Fatalf("Exec on no rows = %v", err)
	}
}
