package eventbus

import (
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestNewEventAndMetadata(t *testing.T) {
	e := NewEvent("created", 42)
	if _, err := uuid.Parse(e.ID); err != nil {
		t.Fatal(err)
	}
	if e.ID == NewEvent("created", nil).ID {
		t.Fatal("duplicate IDs")
	}
	if e.Timestamp.Location() != time.UTC || e.Metadata == nil || len(e.Metadata) != 0 {
		t.Fatalf("invalid event: %+v", e)
	}
	derived := e.WithTraceID("trace").WithUserID("user").WithCorrelationID("correlation")
	if len(e.Metadata) != 0 || derived.Metadata["trace_id"] != "trace" || derived.Metadata["user_id"] != "user" || derived.Metadata["correlation_id"] != "correlation" {
		t.Fatalf("metadata: original=%v derived=%v", e.Metadata, derived.Metadata)
	}
	next := derived.WithMetadata("trace_id", "other")
	if derived.Metadata["trace_id"] != "trace" || next.Metadata["trace_id"] != "other" {
		t.Fatal("metadata maps are shared")
	}
	SetLogger(nil)
	if logger() == nil {
		t.Fatal("nil default logger")
	}
}
