package transactor_test

import (
	"context"
	"database/sql"
	"errors"
	"testing"

	commerceports "github.com/refactorroom/go-fiber-e-commerce/internal/application/ports/commerce"
	"github.com/refactorroom/go-fiber-e-commerce/internal/platform/database/postgres"
	"github.com/refactorroom/go-fiber-e-commerce/internal/platform/database/postgres/transactor"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"gorm.io/gorm/logger"
	"gorm.io/gorm/schema"
)

var _ commerceports.Transactor = transactor.Store{}

type fakePool struct {
	begins     int
	commits    int
	rollbacks  int
	savepoints int
}

func (f *fakePool) PrepareContext(context.Context, string) (*sql.Stmt, error) { return nil, nil }
func (f *fakePool) ExecContext(context.Context, string, ...any) (sql.Result, error) {
	return nil, nil
}
func (f *fakePool) QueryContext(context.Context, string, ...any) (*sql.Rows, error) {
	return nil, nil
}
func (f *fakePool) QueryRowContext(context.Context, string, ...any) *sql.Row { return nil }

type fakeTxPool struct{ *fakePool }

func (f *fakePool) BeginTx(context.Context, *sql.TxOptions) (gorm.ConnPool, error) {
	f.begins++
	return &fakeTxPool{fakePool: f}, nil
}
func (f *fakeTxPool) Commit() error   { f.commits++; return nil }
func (f *fakeTxPool) Rollback() error { f.rollbacks++; return nil }

type fakeDialector struct{ pool *fakePool }

func (d fakeDialector) Name() string { return "fake" }
func (d fakeDialector) Initialize(db *gorm.DB) error {
	db.ConnPool = d.pool
	return nil
}
func (fakeDialector) Migrator(*gorm.DB) gorm.Migrator                { return nil }
func (fakeDialector) DataTypeOf(*schema.Field) string                { return "" }
func (fakeDialector) DefaultValueOf(*schema.Field) clause.Expression { return nil }
func (fakeDialector) BindVarTo(clause.Writer, *gorm.Statement, any)  {}
func (fakeDialector) QuoteTo(clause.Writer, string)                  {}
func (fakeDialector) Explain(sql string, _ ...any) string            { return sql }
func (d fakeDialector) SavePoint(*gorm.DB, string) error             { d.pool.savepoints++; return nil }
func (d fakeDialector) RollbackTo(*gorm.DB, string) error            { return nil }

func newFakeStore(t *testing.T) (postgres.Store, transactor.Store, *fakePool) {
	t.Helper()
	pool := &fakePool{}
	db, err := gorm.Open(fakeDialector{pool: pool}, &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		t.Fatal(err)
	}
	store := postgres.Store{DB: db}
	return store, transactor.Store{Store: store}, pool
}

func TestWithinTransactionAndConn(t *testing.T) {
	store, txStore, pool := newFakeStore(t)
	baseCtx := context.Background()
	if got := store.Conn(baseCtx); got.Statement.ConnPool != pool {
		t.Fatalf("expected base pool outside transaction")
	}

	err := txStore.WithinTransaction(baseCtx, func(txCtx context.Context) error {
		txConn := store.Conn(txCtx)
		if _, ok := txConn.Statement.ConnPool.(*fakeTxPool); !ok {
			t.Fatalf("expected Conn to extract active transaction pool, got %T", txConn.Statement.ConnPool)
		}
		return txStore.WithinTransaction(txCtx, func(nestedCtx context.Context) error {
			nestedConn := store.Conn(nestedCtx)
			if _, ok := nestedConn.Statement.ConnPool.(*fakeTxPool); !ok {
				t.Fatalf("expected Conn to extract nested transaction pool, got %T", nestedConn.Statement.ConnPool)
			}
			return nil
		})
	})
	if err != nil {
		t.Fatalf("WithinTransaction failed: %v", err)
	}
	if pool.begins != 1 || pool.commits != 1 || pool.rollbacks != 0 || pool.savepoints != 1 {
		t.Fatalf("unexpected tx counts: %+v", pool)
	}

	wantErr := errors.New("boom")
	err = txStore.WithinTransaction(baseCtx, func(txCtx context.Context) error {
		return wantErr
	})
	if !errors.Is(err, wantErr) {
		t.Fatalf("got err %v, want %v", err, wantErr)
	}
	if pool.begins != 2 || pool.commits != 1 || pool.rollbacks != 1 {
		t.Fatalf("unexpected tx counts after rollback: %+v", pool)
	}
}
