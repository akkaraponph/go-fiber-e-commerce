package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/refactorroom/go-fiber-e-commerce/internal/core/commerce"
	"gorm.io/gorm"
)

type txKey struct{}

type Store struct{ DB *gorm.DB }

// Conn returns the active transaction carried by ctx, or the base DB connection.
func (s Store) Conn(ctx context.Context) *gorm.DB {
	if tx, ok := ctx.Value(txKey{}).(*gorm.DB); ok && tx != nil {
		return tx.WithContext(ctx)
	}
	return s.DB.WithContext(ctx)
}

// WithinTransaction runs fn inside a database transaction carried in ctx.
// Nested calls join the active transaction via GORM savepoints.
func (s Store) WithinTransaction(ctx context.Context, fn func(context.Context) error) error {
	return s.Conn(ctx).Transaction(func(tx *gorm.DB) error {
		return fn(context.WithValue(ctx, txKey{}, tx))
	})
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

func (s Store) WriteAudit(ctx context.Context, e commerce.AuditEvent) error {
	return s.Exec(ctx, `INSERT INTO change_logs (entity_type, entity_id, action, user_id, description)
		VALUES (?,?,?,?,?)`, e.EntityType, e.EntityID, e.Action, e.UserID, e.Description)
}

func (s Store) AuditEntries(ctx context.Context, limit, offset int) ([]commerce.AuditEntry, error) {
	return Many[commerce.AuditEntry](s, ctx, `SELECT * FROM change_logs ORDER BY timestamp DESC,id LIMIT ? OFFSET ?`, limit, offset)
}
