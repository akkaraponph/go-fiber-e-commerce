package eventbus

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"reflect"
	"strings"
	"testing"
)

func TestMiddleware(t *testing.T) {
	ctx := context.Background()
	e := NewEvent("test", nil)
	var order []string
	wrap := func(name string) Middleware {
		return func(next EventHandler) EventHandler {
			return func(ctx context.Context, e Event) error {
				order = append(order, name+"-in")
				err := next(ctx, e)
				order = append(order, name+"-out")
				return err
			}
		}
	}
	h := Chain(wrap("a"), wrap("b"))(func(context.Context, Event) error { order = append(order, "h"); return nil })
	if err := h(ctx, e); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(order, []string{"a-in", "b-in", "h", "b-out", "a-out"}) {
		t.Fatal(order)
	}
	panicHandler := func(context.Context, Event) error { panic("boom") }
	if err := RecoveryMiddleware(panicHandler)(ctx, e); !errors.Is(err, ErrHandlerPanic) {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	SetLogger(slog.New(slog.NewTextHandler(&buf, nil)))
	t.Cleanup(func() { SetLogger(nil) })
	failure := errors.New("failure")
	if err := LoggingMiddleware(func(context.Context, Event) error { return failure })(ctx, e); !errors.Is(err, failure) || !strings.Contains(buf.String(), "failure") {
		t.Fatalf("err=%v log=%s", err, buf.String())
	}
}

func TestTypedHandler(t *testing.T) {
	type payload struct{ value int }
	called := false
	h := NewTypedHandler("test", func(_ context.Context, p payload) error { called = p.value == 3; return nil })
	if err := h(context.Background(), NewEvent("test", payload{3})); err != nil || !called {
		t.Fatalf("err=%v called=%v", err, called)
	}
	if err := h(context.Background(), NewEvent("test", &payload{3})); !errors.Is(err, ErrInvalidPayloadType) {
		t.Fatal(err)
	}
	if err := h(context.Background(), NewEvent("other", payload{})); err != nil {
		t.Fatal(err)
	}
}
