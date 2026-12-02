package eventbus

import (
	"context"
	"fmt"
)

// Chain applies middleware in order, with the first middleware outermost.
func Chain(middlewares ...Middleware) Middleware {
	return func(h EventHandler) EventHandler {
		for i := len(middlewares) - 1; i >= 0; i-- {
			h = middlewares[i](h)
		}
		return h
	}
}

func invokeHandler(ctx context.Context, e Event, h EventHandler) (err error) {
	defer func() {
		if value := recover(); value != nil {
			err = fmt.Errorf("%w: %v", ErrHandlerPanic, value)
		}
	}()
	return h(ctx, e)
}

// RecoveryMiddleware converts handler panics to ErrHandlerPanic.
func RecoveryMiddleware(h EventHandler) EventHandler {
	return func(ctx context.Context, e Event) error { return invokeHandler(ctx, e, h) }
}

// LoggingMiddleware logs handler failures and returns them unchanged.
func LoggingMiddleware(h EventHandler) EventHandler {
	return func(ctx context.Context, e Event) error {
		err := h(ctx, e)
		if err != nil {
			logger().ErrorContext(ctx, "event handler failed", "event_type", e.Type, "error", err)
		}
		return err
	}
}
