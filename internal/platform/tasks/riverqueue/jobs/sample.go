// Package jobs holds River job arguments and workers. SampleArgs/SampleWorker are a template:
// copy them for a real job, then register the worker in riverqueue.New.
package jobs

import (
	"context"
	"errors"
	"log"
	"strings"

	"github.com/riverqueue/river"
)

// SampleArgs is the payload of the sample job.
type SampleArgs struct {
	Message string `json:"message"`
}

// Kind is the stable job type stored in river_job.kind.
func (SampleArgs) Kind() string { return "sample" }

// SampleWorker logs the message of a SampleArgs job.
type SampleWorker struct {
	river.WorkerDefaults[SampleArgs]
	// Logf receives the job log line; nil uses log.Printf.
	Logf func(format string, args ...any)
}

// Work cancels permanently on an empty message (retrying cannot fix it) and otherwise logs it.
func (w *SampleWorker) Work(ctx context.Context, job *river.Job[SampleArgs]) error {
	if strings.TrimSpace(job.Args.Message) == "" {
		return river.JobCancel(errors.New("sample: message is required"))
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	logf := w.Logf
	if logf == nil {
		logf = log.Printf
	}
	logf("sample job %d: %s", job.ID, job.Args.Message)
	return nil
}
