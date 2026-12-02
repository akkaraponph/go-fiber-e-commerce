package eventbus

import (
	"context"
	"errors"
	"sync"
	"testing"
)

func TestConcurrentOperations(t *testing.T) {
	b := NewInMemoryBus()
	ctx := context.Background()
	start := make(chan struct{})
	var wg, ready sync.WaitGroup
	ready.Add(12)
	resume := make(chan struct{})
	for range 12 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			for i := range 100 {
				if i == 50 {
					ready.Done()
					<-resume
				}
				id, err := b.Subscribe("event", func(context.Context, Event) error { return nil })
				if err != nil && !errors.Is(err, ErrBusClosed) {
					t.Errorf("subscribe: %v", err)
					return
				}
				if err == nil {
					if err := b.Unsubscribe("event", id); err != nil {
						t.Errorf("unsubscribe: %v", err)
						return
					}
				}
				if err := b.Publish(ctx, Event{Type: "event"}); err != nil && !errors.Is(err, ErrBusClosed) {
					t.Errorf("publish: %v", err)
					return
				}
			}
		}()
	}
	wg.Add(1)
	go func() { defer wg.Done(); ready.Wait(); close(resume); _ = b.Close() }()
	close(start)
	wg.Wait()
}
