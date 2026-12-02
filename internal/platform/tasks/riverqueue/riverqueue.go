// Package riverqueue is the River (PostgreSQL) job-queue adapter.
//
// Two clients share one worker registry: a worker client on the pgx driver that runs the queues,
// and an insert-only client on database/sql so jobs can be enqueued inside the GORM transactions
// that the rest of the application uses (a *sql.Tx cannot be turned into a pgx.Tx).
package riverqueue

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/refactorroom/go-fiber-e-commerce/internal/platform/database/postgres"
	"github.com/refactorroom/go-fiber-e-commerce/internal/platform/tasks/riverqueue/jobs"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverdatabasesql"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"
	"github.com/riverqueue/river/rivertype"
	"gorm.io/gorm"
)

// DefaultMaxWorkers is the concurrency of the default queue.
const DefaultMaxWorkers = 100

// Runner owns the River clients and their lifecycle.
type Runner struct {
	client   *river.Client[pgx.Tx]  // runs the queues
	inserter *river.Client[*sql.Tx] // insert-only; joins GORM transactions
	store    postgres.Store
}

// New registers the application workers and builds the clients. pool is used by the worker
// client; store supplies the database/sql handle and the transaction carried in a context.
func New(pool *pgxpool.Pool, store postgres.Store) (*Runner, error) {
	workers := river.NewWorkers()
	river.AddWorker(workers, &jobs.SampleWorker{})
	return newRunner(pool, store, workers)
}

func newRunner(pool *pgxpool.Pool, store postgres.Store, workers *river.Workers) (*Runner, error) {
	if pool == nil {
		return nil, errors.New("river client: pgx pool is required")
	}
	if store.DB == nil {
		return nil, errors.New("river inserter: database is required")
	}
	client, err := river.NewClient(riverpgxv5.New(pool), &river.Config{
		Queues:  map[string]river.QueueConfig{river.QueueDefault: {MaxWorkers: DefaultMaxWorkers}},
		Workers: workers,
	})
	if err != nil {
		return nil, fmt.Errorf("river client: %w", err)
	}
	sqlDB, err := store.DB.DB()
	if err != nil {
		return nil, fmt.Errorf("river inserter: %w", err)
	}
	inserter, err := river.NewClient(riverdatabasesql.New(sqlDB), &river.Config{Workers: workers})
	if err != nil {
		return nil, fmt.Errorf("river inserter: %w", err)
	}
	return &Runner{client: client, inserter: inserter, store: store}, nil
}

// Start begins fetching and working jobs. Cancelling ctx is a hard stop that cancels running
// jobs, so callers pass a context that signals do not cancel and stop through Shutdown.
func (r *Runner) Start(ctx context.Context) error { return r.client.Start(ctx) }

// Stop gracefully stops fetching and waits for running jobs, until ctx is done.
func (r *Runner) Stop(ctx context.Context) error { return r.client.Stop(ctx) }

// Shutdown stops gracefully within graceful; if that expires it cancels running jobs and waits
// up to hard. Both errors are returned joined.
func (r *Runner) Shutdown(graceful, hard time.Duration) error {
	ctx, cancel := context.WithTimeout(context.Background(), graceful)
	defer cancel()
	err := r.Stop(ctx)
	if !errors.Is(err, context.DeadlineExceeded) {
		return err
	}
	hardCtx, hardCancel := context.WithTimeout(context.Background(), hard)
	defer hardCancel()
	return errors.Join(err, r.client.StopAndCancel(hardCtx))
}

// Enqueue inserts a job. When ctx carries a transaction (postgres.WithTx, Transactor.WithinTransaction)
// the insert joins it, so the job exists only if that transaction commits.
func (r *Runner) Enqueue(ctx context.Context, args river.JobArgs, opts *river.InsertOpts) (*rivertype.JobInsertResult, error) {
	switch pool := r.store.Conn(ctx).Statement.ConnPool.(type) {
	case *sql.Tx:
		return r.inserter.InsertTx(ctx, pool, args, opts)
	case gorm.TxCommitter:
		return nil, errors.New("riverqueue: unsupported transaction type")
	default:
		return r.client.Insert(ctx, args, opts)
	}
}

// InsertTx is the pgx-native path for code that already holds a pgx transaction.
func (r *Runner) InsertTx(ctx context.Context, tx pgx.Tx, args river.JobArgs, opts *river.InsertOpts) (*rivertype.JobInsertResult, error) {
	return r.client.InsertTx(ctx, tx, args, opts)
}
