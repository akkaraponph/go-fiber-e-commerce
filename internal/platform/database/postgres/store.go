package postgres

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/refactorroom/go-fiber-e-commerce/internal/application/domain/commerce"
	"gorm.io/gorm"
)

type txKey struct{}

type Store struct{ DB *gorm.DB }

// WithTx returns a child context carrying tx for Store.Conn calls.
func WithTx(ctx context.Context, tx *gorm.DB) context.Context {
	return context.WithValue(ctx, txKey{}, tx)
}

// Conn returns the active transaction carried by ctx, or the base DB connection.
func (s Store) Conn(ctx context.Context) *gorm.DB {
	if tx, ok := ctx.Value(txKey{}).(*gorm.DB); ok && tx != nil {
		return tx.WithContext(ctx)
	}
	return s.DB.WithContext(ctx)
}

func Error(err error) error {
	var pg *pgconn.PgError
	if errors.As(err, &pg) {
		switch pg.Code {
		case "23505":
			return commerce.ErrConflict
		case "23503":
			return commerce.ErrMissing
		case "22001", "22003", "22007", "22008", "23502", "23514":
			return commerce.ErrInvalid
		}
	}
	return err
}

func One[T any](s Store, ctx context.Context, query string, args ...any) (T, error) {
	var row T
	res := s.Conn(ctx).Raw(query, args...).Scan(&row)
	if res.Error != nil {
		return row, Error(res.Error)
	}
	if res.RowsAffected == 0 {
		return row, commerce.ErrMissing
	}
	return row, nil
}

func Many[T any](s Store, ctx context.Context, query string, args ...any) ([]T, error) {
	rows := make([]T, 0)
	res := s.Conn(ctx).Raw(query, args...).Scan(&rows)
	return rows, Error(res.Error)
}

func (s Store) Exec(ctx context.Context, query string, args ...any) error {
	return Error(s.Conn(ctx).Exec(query, args...).Error)
}

func (s Store) Change(ctx context.Context, query string, args ...any) error {
	res := s.Conn(ctx).Exec(query, args...)
	if res.Error != nil {
		return Error(res.Error)
	}
	if res.RowsAffected == 0 {
		return commerce.ErrMissing
	}
	return nil
}
