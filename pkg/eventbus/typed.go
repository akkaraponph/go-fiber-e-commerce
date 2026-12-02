package eventbus

import (
	"context"
	"fmt"
)

// NewTypedHandler adapts a payload handler for the specified event type.
func NewTypedHandler[T any](eventType string, fn func(context.Context, T) error) EventHandler {
	return func(ctx context.Context, e Event) error {
		if e.Type != eventType {
			return nil
		}
		payload, ok := e.Payload.(T)
		if !ok {
			return fmt.Errorf("%w: event %q", ErrInvalidPayloadType, eventType)
		}
		return fn(ctx, payload)
	}
}
