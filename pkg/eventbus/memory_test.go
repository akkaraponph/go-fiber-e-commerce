package eventbus

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"
)

func TestDispatchAndErrors(t *testing.T) {
	b := NewInMemoryBus()
	ctx := context.Background()
	e := NewEvent("created", 42)
	var order []string
	first, second := errors.New("first"), errors.New("second")
	add := func(typ, name string, err error) string {
		t.Helper()
		id, got := b.Subscribe(typ, func(_ context.Context, got Event) error {
			if got.ID != e.ID || got.Type != e.Type || got.Payload != e.Payload {
				t.Errorf("event changed: %+v", got)
			}
			order = append(order, name)
			return err
		})
		if got != nil {
			t.Fatal(got)
		}
		return id
	}
	add(AllEvents, "wild", nil)
	id := add("created", "one", first)
	add("created", "two", second)
	if err := b.Publish(ctx, e); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(order, []string{"one", "two", "wild"}) {
		t.Fatal(order)
	}
	order = nil
	err := b.PublishStrict(ctx, e)
	if !errors.Is(err, first) || !errors.Is(err, second) || len(order) != 3 {
		t.Fatalf("err=%v order=%v", err, order)
	}
	if err := b.Unsubscribe("created", id); err != nil {
		t.Fatal(err)
	}
	order = nil
	_ = b.Publish(ctx, e)
	if !reflect.DeepEqual(order, []string{"two", "wild"}) {
		t.Fatal(order)
	}
	if !errors.Is(b.Unsubscribe("created", id), ErrHandlerNotFound) || !errors.Is(b.Unsubscribe("missing", "id"), ErrHandlerNotFound) {
		t.Fatal("missing handler accepted")
	}
	for _, typ := range []string{"", AllEvents} {
		if !errors.Is(b.Publish(ctx, Event{Type: typ}), ErrInvalidEventType) {
			t.Fatalf("accepted type %q", typ)
		}
	}
	if _, err := b.Subscribe("", func(context.Context, Event) error { return nil }); !errors.Is(err, ErrInvalidEventType) {
		t.Fatal(err)
	}
	if _, err := b.Subscribe("created", nil); !errors.Is(err, ErrNilHandler) {
		t.Fatal(err)
	}
	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	order = nil
	if !errors.Is(b.Publish(cancelled, e), context.Canceled) || len(order) != 0 {
		t.Fatal("cancelled dispatch")
	}
	if err := NewInMemoryBus().Publish(ctx, Event{Type: "unhandled"}); err != nil {
		t.Fatal(err)
	}
	if err := b.Close(); err != nil {
		t.Fatal(err)
	}
	if err := b.Close(); err != nil {
		t.Fatal(err)
	}
	if !errors.Is(b.Publish(ctx, e), ErrBusClosed) {
		t.Fatal("publish after close")
	}
	if _, err := b.Subscribe("created", nil); !errors.Is(err, ErrBusClosed) {
		t.Fatal(err)
	}
	if err := b.Unsubscribe("created", id); err != nil {
		t.Fatal(err)
	}
}

func TestReentrantSnapshot(t *testing.T) {
	b := NewInMemoryBus()
	var calls []string
	nested := false
	var id string
	id, _ = b.Subscribe("created", func(ctx context.Context, e Event) error {
		calls = append(calls, "original")
		if !nested {
			nested = true
			if err := b.Unsubscribe("created", id); err != nil {
				return err
			}
			_, err := b.Subscribe("created", func(context.Context, Event) error { calls = append(calls, "new"); return nil })
			if err != nil {
				return err
			}
			return b.Publish(ctx, e)
		}
		return nil
	})
	_, _ = b.Subscribe("created", func(context.Context, Event) error { calls = append(calls, "remaining"); return nil })
	done := make(chan error, 1)
	go func() { done <- b.Publish(context.Background(), NewEvent("created", nil)) }()
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(time.Second):
		t.Fatal("dispatch deadlocked")
	}
	if !reflect.DeepEqual(calls, []string{"original", "remaining", "new", "remaining"}) {
		t.Fatal(calls)
	}
}

func TestPanicContinuesDispatch(t *testing.T) {
	b := NewInMemoryBus()
	called := 0
	_, _ = b.Subscribe("test", func(context.Context, Event) error { panic("boom") })
	_, _ = b.Subscribe("test", func(context.Context, Event) error { called++; return nil })
	e := NewEvent("test", nil)
	if err := b.PublishStrict(context.Background(), e); !errors.Is(err, ErrHandlerPanic) || called != 1 {
		t.Fatalf("err=%v called=%d", err, called)
	}
	if err := b.Publish(context.Background(), e); err != nil || called != 2 {
		t.Fatalf("err=%v called=%d", err, called)
	}
}

func TestCloseDoesNotWaitForDispatch(t *testing.T) {
	b := NewInMemoryBus()
	started, release, done := make(chan struct{}), make(chan struct{}), make(chan error, 1)
	_, err := b.Subscribe("test", func(context.Context, Event) error { close(started); <-release; return nil })
	if err != nil {
		t.Fatal(err)
	}
	go func() { done <- b.Publish(context.Background(), NewEvent("test", nil)) }()
	<-started
	closed := make(chan error, 1)
	go func() { closed <- b.Close() }()
	select {
	case err := <-closed:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(time.Second):
		close(release)
		t.Fatal("close waited for handler")
	}
	close(release)
	if err := <-done; err != nil {
		t.Fatal(err)
	}
}
