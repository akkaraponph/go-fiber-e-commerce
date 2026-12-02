package eventbus

import "errors"

var (
	ErrBusClosed          = errors.New("event bus closed")
	ErrHandlerNotFound    = errors.New("event handler not found")
	ErrNilHandler         = errors.New("nil event handler")
	ErrHandlerPanic       = errors.New("event handler panicked")
	ErrInvalidEventType   = errors.New("invalid event type")
	ErrInvalidPayloadType = errors.New("invalid event payload type")
)
