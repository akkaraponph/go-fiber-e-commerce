package jobs

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"
)

func job(id int64, msg string) *river.Job[SampleArgs] {
	return &river.Job[SampleArgs]{JobRow: &rivertype.JobRow{ID: id}, Args: SampleArgs{Message: msg}}
}

func TestSampleKind(t *testing.T) {
	if got := (SampleArgs{}).Kind(); got != "sample" {
		t.Fatalf("Kind = %q", got)
	}
}

func TestSampleWorkLogsMessage(t *testing.T) {
	var logged string
	w := &SampleWorker{Logf: func(f string, a ...any) { logged = fmt.Sprintf(f, a...) }}
	if err := w.Work(context.Background(), job(7, "hello")); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(logged, "7") || !strings.Contains(logged, "hello") {
		t.Fatalf("log = %q", logged)
	}
}

func TestSampleWorkEmptyMessageCancelsPermanently(t *testing.T) {
	w := &SampleWorker{Logf: func(string, ...any) { t.Fatal("must not log") }}
	for _, msg := range []string{"", "   "} {
		err := w.Work(context.Background(), job(1, msg))
		var cancel *river.JobCancelError
		if !errors.As(err, &cancel) {
			t.Fatalf("message %q: err = %v, want JobCancelError", msg, err)
		}
	}
}

func TestSampleWorkReturnsContextError(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	w := &SampleWorker{Logf: func(string, ...any) { t.Fatal("must not log") }}
	if err := w.Work(ctx, job(1, "x")); !errors.Is(err, context.Canceled) {
		t.Fatalf("err = %v", err)
	}
}
