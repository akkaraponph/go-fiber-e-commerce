package eventbus

import (
	"context"
	"errors"
	"sync"

	"github.com/google/uuid"
)

type handlerEntry struct {
	id      string
	handler EventHandler
}

// InMemoryBus dispatches events synchronously to a snapshot of subscribers.
type InMemoryBus struct {
	mu       sync.RWMutex
	handlers map[string][]handlerEntry
	closed   bool
}

var _ Bus = (*InMemoryBus)(nil)
var _ StrictPublisher = (*InMemoryBus)(nil)

func NewInMemoryBus() *InMemoryBus { return &InMemoryBus{handlers: make(map[string][]handlerEntry)} }

func (b *InMemoryBus) Subscribe(eventType string, h EventHandler) (string, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.closed {
		return "", ErrBusClosed
	}
	if eventType == "" {
		return "", ErrInvalidEventType
	}
	if h == nil {
		return "", ErrNilHandler
	}
	id := uuid.NewString()
	if b.handlers == nil {
		b.handlers = make(map[string][]handlerEntry)
	}
	b.handlers[eventType] = append(b.handlers[eventType], handlerEntry{id, h})
	return id, nil
}

func (b *InMemoryBus) Unsubscribe(eventType, id string) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.closed {
		return nil
	}
	entries := b.handlers[eventType]
	for i, entry := range entries {
		if entry.id == id {
			entries = append(entries[:i], entries[i+1:]...)
			if len(entries) == 0 {
				delete(b.handlers, eventType)
			} else {
				b.handlers[eventType] = entries
			}
			return nil
		}
	}
	return ErrHandlerNotFound
}

func (b *InMemoryBus) Publish(ctx context.Context, e Event) error { return b.publish(ctx, e, false) }
func (b *InMemoryBus) PublishStrict(ctx context.Context, e Event) error {
	return b.publish(ctx, e, true)
}

func (b *InMemoryBus) publish(ctx context.Context, e Event, strict bool) error {
	b.mu.RLock()
	if b.closed {
		b.mu.RUnlock()
		return ErrBusClosed
	}
	if e.Type == "" || e.Type == AllEvents {
		b.mu.RUnlock()
		return ErrInvalidEventType
	}
	if err := ctx.Err(); err != nil {
		b.mu.RUnlock()
		return err
	}
	entries := make([]handlerEntry, 0, len(b.handlers[e.Type])+len(b.handlers[AllEvents]))
	entries = append(entries, b.handlers[e.Type]...)
	entries = append(entries, b.handlers[AllEvents]...)
	b.mu.RUnlock()
	var failures []error
	for _, entry := range entries {
		if err := invokeHandler(ctx, e, entry.handler); err != nil {
			logger().ErrorContext(ctx, "event handler failed", "event_type", e.Type, "handler_id", entry.id, "error", err)
			if strict {
				failures = append(failures, err)
			}
		}
	}
	return errors.Join(failures...)
}

func (b *InMemoryBus) Close() error {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.closed = true
	b.handlers = nil
	return nil
}
