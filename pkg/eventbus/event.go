package eventbus

import (
	"context"
	"time"

	"github.com/google/uuid"
)

type Event struct {
	ID        string
	Type      string
	Payload   any
	Metadata  map[string]string
	Timestamp time.Time
}

type EventHandler func(context.Context, Event) error

func NewEvent(eventType string, payload any) Event {
	return Event{ID: uuid.NewString(), Type: eventType, Payload: payload, Metadata: make(map[string]string), Timestamp: time.Now().UTC()}
}

func (e Event) WithMetadata(key, value string) Event {
	metadata := make(map[string]string, len(e.Metadata)+1)
	for k, v := range e.Metadata {
		metadata[k] = v
	}
	metadata[key] = value
	e.Metadata = metadata
	return e
}
func (e Event) WithTraceID(id string) Event       { return e.WithMetadata("trace_id", id) }
func (e Event) WithUserID(id string) Event        { return e.WithMetadata("user_id", id) }
func (e Event) WithCorrelationID(id string) Event { return e.WithMetadata("correlation_id", id) }
