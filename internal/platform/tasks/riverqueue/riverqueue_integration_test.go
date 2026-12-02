package riverqueue

import (
	"context"
	"errors"
	"net/url"
	"os"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/refactorroom/go-fiber-e-commerce/internal/platform/database/postgres"
	"github.com/refactorroom/go-fiber-e-commerce/internal/platform/database/postgres/transactor"
	"github.com/refactorroom/go-fiber-e-commerce/internal/platform/tasks/riverqueue/jobs"
	"github.com/riverqueue/river"
	pgdriver "gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

type blockingArgs struct{}

func (blockingArgs) Kind() string { return "test_blocking" }

type blockingWorker struct {
	river.WorkerDefaults[blockingArgs]
	started chan struct{}
	release chan struct{}
	ctxErr  chan error
}

func (w *blockingWorker) Work(ctx context.Context, _ *river.Job[blockingArgs]) error {
	close(w.started)
	select {
	case <-w.release:
		return nil
	case <-ctx.Done():
		w.ctxErr <- ctx.Err()
		return ctx.Err()
	}
}

type unregisteredArgs struct{}

func (unregisteredArgs) Kind() string { return "test_unregistered" }

type env struct {
	db    *gorm.DB
	pool  *pgxpool.Pool
	store postgres.Store
	tx    transactor.Store
	dsn   string
}

// newEnv creates a throwaway database from TEST_DB_URL and migrates River into it.
func newEnv(t *testing.T) env {
	t.Helper()
	root := os.Getenv("TEST_DB_URL")
	if root == "" {
		t.Skip("TEST_DB_URL not set")
	}
	open := func(dsn string, cfg *gorm.Config) *gorm.DB {
		cfg.Logger = logger.Default.LogMode(logger.Silent)
		db, err := gorm.Open(pgdriver.Open(dsn), cfg)
		if err != nil {
			t.Fatal(err)
		}
		sqlDB, _ := db.DB()
		t.Cleanup(func() { sqlDB.Close() })
		return db
	}
	admin := open(root, &gorm.Config{})
	name := "river_" + uuid.NewString()[:8]
	if err := admin.Exec(`CREATE DATABASE ` + name).Error; err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { admin.Exec(`DROP DATABASE IF EXISTS ` + name + ` WITH (FORCE)`) })
	u, err := url.Parse(root)
	if err != nil {
		t.Fatal(err)
	}
	u.Path = "/" + name
	db := open(u.String(), &gorm.Config{})
	for i := 0; i < 2; i++ { // second run proves idempotency
		if err := db.Transaction(Migrate); err != nil {
			t.Fatalf("migrate run %d: %v", i+1, err)
		}
	}
	pool, err := pgxpool.New(context.Background(), u.String())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	store := postgres.Store{DB: db}
	return env{db: db, pool: pool, store: store, tx: transactor.Store{Store: store}, dsn: u.String()}
}

func (e env) runner(t *testing.T) *Runner {
	t.Helper()
	r, err := New(e.pool, e.store)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func (e env) count(t *testing.T, where string, args ...any) int64 {
	t.Helper()
	var n int64
	if err := e.db.Raw(`SELECT count(*) FROM river_job WHERE `+where, args...).Scan(&n).Error; err != nil {
		t.Fatal(err)
	}
	return n
}

func TestRiverTablesMigrated(t *testing.T) {
	e := newEnv(t)
	var n int64
	if err := e.db.Raw(`SELECT count(*) FROM river_migration`).Scan(&n).Error; err != nil || n == 0 {
		t.Fatalf("river_migration rows = %d, %v", n, err)
	}
}

func TestMigrateRequiresTransaction(t *testing.T) {
	e := newEnv(t)
	if err := Migrate(e.db); err == nil {
		t.Fatal("Migrate outside a transaction must fail")
	}
}

func TestNewRejectsNilPool(t *testing.T) {
	if _, err := New(nil, postgres.Store{}); err == nil {
		t.Fatal("expected error")
	}
}

func TestEnqueueCommitsWithTransaction(t *testing.T) {
	e := newEnv(t)
	r := e.runner(t)
	err := e.tx.WithinTransaction(context.Background(), func(ctx context.Context) error {
		_, err := r.Enqueue(ctx, jobs.SampleArgs{Message: "commit"}, nil)
		if err != nil {
			return err
		}
		if n := e.count(t, `kind='sample'`); n != 0 {
			t.Errorf("job visible outside the open transaction: %d", n)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if n := e.count(t, `kind='sample' AND args->>'message'='commit'`); n != 1 {
		t.Fatalf("jobs = %d, want 1", n)
	}
}

func TestEnqueueRollsBackWithTransaction(t *testing.T) {
	e := newEnv(t)
	r := e.runner(t)
	boom := errors.New("boom")
	err := e.tx.WithinTransaction(context.Background(), func(ctx context.Context) error {
		if _, err := r.Enqueue(ctx, jobs.SampleArgs{Message: "rollback"}, nil); err != nil {
			return err
		}
		return boom
	})
	if !errors.Is(err, boom) {
		t.Fatalf("err = %v", err)
	}
	if n := e.count(t, `kind='sample'`); n != 0 {
		t.Fatalf("jobs = %d after rollback, want 0", n)
	}
}

func TestEnqueueInNestedTransactionRollsBackWithOuter(t *testing.T) {
	e := newEnv(t)
	r := e.runner(t)
	boom := errors.New("boom")
	err := e.tx.WithinTransaction(context.Background(), func(ctx context.Context) error {
		if err := e.tx.WithinTransaction(ctx, func(ctx context.Context) error {
			_, err := r.Enqueue(ctx, jobs.SampleArgs{Message: "nested"}, nil)
			return err
		}); err != nil {
			return err
		}
		return boom
	})
	if !errors.Is(err, boom) {
		t.Fatalf("err = %v", err)
	}
	if n := e.count(t, `kind='sample'`); n != 0 {
		t.Fatalf("jobs = %d, want 0", n)
	}
}

func TestEnqueueWithoutTransaction(t *testing.T) {
	e := newEnv(t)
	r := e.runner(t)
	if _, err := r.Enqueue(context.Background(), jobs.SampleArgs{Message: "plain"}, nil); err != nil {
		t.Fatal(err)
	}
	if n := e.count(t, `kind='sample' AND args->>'message'='plain'`); n != 1 {
		t.Fatalf("jobs = %d, want 1", n)
	}
}

func TestEnqueueUnknownKindRejectedInTransaction(t *testing.T) {
	e := newEnv(t)
	r := e.runner(t)
	err := e.tx.WithinTransaction(context.Background(), func(ctx context.Context) error {
		_, err := r.Enqueue(ctx, unregisteredArgs{}, nil)
		return err
	})
	if err == nil {
		t.Fatal("unregistered kind must be rejected")
	}
	if n := e.count(t, `kind='test_unregistered'`); n != 0 {
		t.Fatalf("jobs = %d", n)
	}
}

func TestEnqueueRejectsPreparedStatementTransaction(t *testing.T) {
	e := newEnv(t)
	r := e.runner(t)
	prepared, err := gorm.Open(pgdriver.Open(e.dsn), &gorm.Config{PrepareStmt: true, Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		t.Fatal(err)
	}
	err = prepared.Transaction(func(tx *gorm.DB) error {
		_, err := r.Enqueue(postgres.WithTx(context.Background(), tx), jobs.SampleArgs{Message: "x"}, nil)
		return err
	})
	if err == nil {
		t.Fatal("expected unsupported transaction error")
	}
	if n := e.count(t, `kind='sample'`); n != 0 {
		t.Fatalf("jobs = %d, want 0 (no silent non-transactional insert)", n)
	}
}

func blockingRunner(t *testing.T, e env) (*Runner, *blockingWorker) {
	t.Helper()
	w := &blockingWorker{started: make(chan struct{}), release: make(chan struct{}), ctxErr: make(chan error, 1)}
	workers := river.NewWorkers()
	river.AddWorker(workers, w)
	r, err := newRunner(e.pool, e.store, workers)
	if err != nil {
		t.Fatal(err)
	}
	return r, w
}

func TestStopWaitsForRunningJob(t *testing.T) {
	e := newEnv(t)
	r, w := blockingRunner(t, e)
	if err := r.Start(context.Background()); err != nil {
		t.Fatal(err)
	}
	if _, err := r.Enqueue(context.Background(), blockingArgs{}, nil); err != nil {
		t.Fatal(err)
	}
	select {
	case <-w.started:
	case <-time.After(10 * time.Second):
		t.Fatal("job never started")
	}
	stopped := make(chan error, 1)
	go func() { stopped <- r.Shutdown(10*time.Second, time.Second) }()
	select {
	case err := <-stopped:
		t.Fatalf("Shutdown returned before the job finished: %v", err)
	case <-time.After(300 * time.Millisecond):
	}
	close(w.release)
	if err := <-stopped; err != nil {
		t.Fatalf("Shutdown: %v", err)
	}
	if n := e.count(t, `kind='test_blocking' AND state='completed'`); n != 1 {
		t.Fatalf("completed jobs = %d, want 1", n)
	}
}

func TestShutdownCancelsJobAfterGracePeriod(t *testing.T) {
	e := newEnv(t)
	r, w := blockingRunner(t, e)
	if err := r.Start(context.Background()); err != nil {
		t.Fatal(err)
	}
	if _, err := r.Enqueue(context.Background(), blockingArgs{}, nil); err != nil {
		t.Fatal(err)
	}
	select {
	case <-w.started:
	case <-time.After(10 * time.Second):
		t.Fatal("job never started")
	}
	err := r.Shutdown(100*time.Millisecond, 10*time.Second)
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("err = %v, want DeadlineExceeded", err)
	}
	select {
	case ctxErr := <-w.ctxErr:
		if ctxErr == nil {
			t.Fatal("job context was not cancelled")
		}
	default:
		t.Fatal("job was not cancelled by the hard stop")
	}
}
