package service_test

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"github.com/google/uuid"
	commerce "github.com/refactorroom/go-fiber-e-commerce/internal/application/domain/commerce"
	service "github.com/refactorroom/go-fiber-e-commerce/internal/application/services/commerce"
)

type auditReader struct {
	calls         int
	ctx           context.Context
	limit, offset int
	entries       []commerce.AuditEntry
	err           error
}

func (r *auditReader) AuditEntries(ctx context.Context, limit, offset int) ([]commerce.AuditEntry, error) {
	r.calls++
	r.ctx, r.limit, r.offset = ctx, limit, offset
	return r.entries, r.err
}
func TestListAudit(t *testing.T) {
	type contextKey struct{}
	ctx := context.WithValue(context.Background(), contextKey{}, "request")
	failure := errors.New("reader failed")
	entries := []commerce.AuditEntry{{AuditEvent: commerce.AuditEvent{ID: uuid.New()}}}
	authorized := commerce.Actor{ID: uuid.New(), Permissions: map[string]bool{commerce.ReadAudit: true}}
	for _, tc := range []struct {
		name               string
		actor              commerce.Actor
		readerErr, wantErr error
		calls              int
	}{
		{name: "authorized", actor: authorized, calls: 1},
		{name: "zero ID", actor: commerce.Actor{Permissions: map[string]bool{commerce.ReadAudit: true}}, wantErr: commerce.ErrUnauthorized},
		{name: "missing permission", actor: commerce.Actor{ID: uuid.New()}, wantErr: commerce.ErrDenied},
		{name: "reader failure", actor: authorized, readerErr: failure, wantErr: failure, calls: 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			reader := &auditReader{entries: entries, err: tc.readerErr}
			got, err := service.ListAudit(ctx, reader, tc.actor, -4, 7)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("error = %v, want %v", err, tc.wantErr)
			}
			if reader.calls != tc.calls {
				t.Fatalf("calls = %d, want %d", reader.calls, tc.calls)
			}
			if tc.calls == 1 && (reader.ctx != ctx || reader.limit != -4 || reader.offset != 7) {
				t.Fatal("context or pagination not forwarded")
			}
			if tc.wantErr == nil && !reflect.DeepEqual(got, entries) {
				t.Fatalf("entries = %v, want %v", got, entries)
			}
		})
	}
}
