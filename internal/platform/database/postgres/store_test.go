package postgres_test

import (
	"context"
	"database/sql"
	"errors"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/refactorroom/go-fiber-e-commerce/internal/application/domain/commerce"
	"github.com/refactorroom/go-fiber-e-commerce/internal/platform/database/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"gorm.io/gorm/logger"
	"gorm.io/gorm/schema"
)

type fakePool struct{}

func (*fakePool) PrepareContext(context.Context, string) (*sql.Stmt, error) { return nil, nil }
func (*fakePool) ExecContext(context.Context, string, ...any) (sql.Result, error) {
	return nil, nil
}
func (*fakePool) QueryContext(context.Context, string, ...any) (*sql.Rows, error) {
	return nil, nil
}
func (*fakePool) QueryRowContext(context.Context, string, ...any) *sql.Row { return nil }

type fakeDialector struct{ pool gorm.ConnPool }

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

func TestStoreConnAndWithTx(t *testing.T) {
	basePool := &fakePool{}
	txPool := &fakePool{}
	baseDB, err := gorm.Open(fakeDialector{pool: basePool}, &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		t.Fatal(err)
	}
	txDB, err := gorm.Open(fakeDialector{pool: txPool}, &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		t.Fatal(err)
	}
	store := postgres.Store{DB: baseDB}

	if got := store.Conn(context.Background()); got.Statement.ConnPool != basePool {
		t.Fatalf("expected base pool outside transaction")
	}
	if got := store.Conn(postgres.WithTx(context.Background(), nil)); got.Statement.ConnPool != basePool {
		t.Fatalf("expected base pool for nil tx")
	}
	if got := store.Conn(postgres.WithTx(context.Background(), txDB)); got.Statement.ConnPool != txPool {
		t.Fatalf("expected tx pool from context")
	}
}

func TestErrorMapping(t *testing.T) {
	other := errors.New("other")
	for _, tc := range []struct {
		err  error
		want error
	}{
		{&pgconn.PgError{Code: "23505"}, commerce.ErrConflict},
		{&pgconn.PgError{Code: "23503"}, commerce.ErrMissing},
		{&pgconn.PgError{Code: "23514"}, commerce.ErrInvalid},
		{&pgconn.PgError{Code: "22001"}, commerce.ErrInvalid},
		{&pgconn.PgError{Code: "22003"}, commerce.ErrInvalid},
		{&pgconn.PgError{Code: "22007"}, commerce.ErrInvalid},
		{&pgconn.PgError{Code: "22008"}, commerce.ErrInvalid},
		{&pgconn.PgError{Code: "23502"}, commerce.ErrInvalid},
		{other, other},
	} {
		if got := postgres.Error(tc.err); !errors.Is(got, tc.want) {
			t.Fatalf("Error(%v) = %v, want %v", tc.err, got, tc.want)
		}
	}
}
