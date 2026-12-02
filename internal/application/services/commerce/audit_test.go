package service_test

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	commerce "github.com/refactorroom/go-fiber-e-commerce/internal/application/domain/commerce"
	service "github.com/refactorroom/go-fiber-e-commerce/internal/application/services/commerce"
)

type auditWriterFunc func(context.Context, commerce.AuditEvent) error

func (f auditWriterFunc) WriteAudit(ctx context.Context, event commerce.AuditEvent) error {
	return f(ctx, event)
}

func TestAuditRecorderForwardsEventAndContext(t *testing.T) {
	event := commerce.AuditEvent{
		EntityType: "entity", EntityID: uuid.New(), Action: "change",
		UserID: uuid.New(), Description: "caller-supplied description",
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	calls := 0
	recorder := service.NewAuditRecorder(auditWriterFunc(func(gotCtx context.Context, got commerce.AuditEvent) error {
		calls++
		if gotCtx != ctx || got != event {
			t.Fatalf("writer received context %v and event %+v", gotCtx, got)
		}
		return nil
	}))

	if err := recorder.Record(ctx, event); err != nil || calls != 1 {
		t.Fatalf("Record returned %v after %d writes", err, calls)
	}
}

func TestAuditRecorderRejectsIncompleteEvents(t *testing.T) {
	valid := commerce.AuditEvent{EntityType: "entity", EntityID: uuid.New(), Action: "change", UserID: uuid.New()}
	for _, test := range []struct {
		name   string
		change func(*commerce.AuditEvent)
	}{
		{"missing actor", func(e *commerce.AuditEvent) { e.UserID = uuid.Nil }},
		{"missing entity ID", func(e *commerce.AuditEvent) { e.EntityID = uuid.Nil }},
		{"blank entity type", func(e *commerce.AuditEvent) { e.EntityType = " " }},
		{"blank action", func(e *commerce.AuditEvent) { e.Action = "\t" }},
	} {
		t.Run(test.name, func(t *testing.T) {
			event := valid
			test.change(&event)
			recorder := service.NewAuditRecorder(auditWriterFunc(func(context.Context, commerce.AuditEvent) error {
				t.Fatal("invalid event reached the writer")
				return nil
			}))
			if err := recorder.Record(context.Background(), event); !errors.Is(err, commerce.ErrInvalid) {
				t.Fatalf("Record error = %v, want %v", err, commerce.ErrInvalid)
			}
		})
	}
}

func TestAuditRecorderReturnsPersistenceError(t *testing.T) {
	want := errors.New("audit write failed")
	recorder := service.NewAuditRecorder(auditWriterFunc(func(context.Context, commerce.AuditEvent) error {
		return want
	}))
	event := commerce.AuditEvent{EntityType: "entity", EntityID: uuid.New(), Action: "change", UserID: uuid.New()}
	if err := recorder.Record(context.Background(), event); err != want {
		t.Fatalf("Record error = %v, want %v", err, want)
	}
}
