# River job queue

PostgreSQL-backed background jobs with [River](https://riverqueue.com) (`github.com/riverqueue/river` v0.51.2).
This is platform infrastructure: modules reach it through a port they own, never from `domain/`, `port/` or `application/`.

| Path | Purpose |
|------|---------|
| `riverqueue.go` | `Runner`: clients, `Start`, `Stop`, `Shutdown`, `Enqueue`, `InsertTx` |
| `migrate.go` | `Migrate`, a `database.Migrator` that applies River's schema |
| `jobs/` | Job args and workers. `SampleArgs` / `SampleWorker` are a template |

## Two clients

Application transactions are GORM transactions (a `*sql.Tx` underneath), and a pgx transaction cannot be
derived from one. So `Runner` holds:

- a **worker client** (`riverpgxv5.New(pgxpool)`, `default` queue, `MaxWorkers: 100`) that runs jobs, and
- an **insert-only client** (`riverdatabasesql`) over the GORM `*sql.DB`, never started, used to enqueue inside GORM transactions.

Both share one `river.Workers`, so unknown job kinds are rejected at insert time.

## Adding a job

1. Add args (`Kind() string`) and a worker embedding `river.WorkerDefaults[Args]` under `jobs/`.
2. Register it in `riverqueue.New` with `river.AddWorker`.

Return `river.JobCancel(err)` for failures that retrying cannot fix.

## Enqueue atomically with your writes

```go
err := transactor.WithinTransaction(ctx, func(ctx context.Context) error {
    if err := repo.Save(ctx, order); err != nil { // uses the transaction in ctx
        return err
    }
    _, err := runner.Enqueue(ctx, jobs.SampleArgs{Message: "order saved"}, nil)
    return err // commit => job exists; error => rolled back, no job
})
```

`Enqueue` uses `InsertTx(ctx, tx, args, nil)` on the transaction carried by `ctx` (nested savepoints included) and
falls back to a plain insert when `ctx` has none. If a transaction type it cannot join is found (for example a
GORM `PrepareStmt` transaction) it returns an error instead of inserting outside the transaction.
Code that already holds a `pgx.Tx` can call `Runner.InsertTx` directly.

## Migrations

- `DB_RUN_MIGRATION=true`: `riverqueue.Migrate` runs inside the shared migration transaction (`app.Migrations()`).
- Otherwise run `make river-migrate` (uses `DB_URL`) before starting the app. Without River's tables `Start` fails and the process exits.

## Lifecycle

`cmd/main.go` builds a second `pgxpool` from `DB_URL` (add its connections to your database budget; tune with
`pool_max_conns` in the URL), calls `Start` with `context.WithoutCancel(ctx)` and, after the HTTP server stops,
`Shutdown(30s, 10s)`. River treats cancelling the `Start` context as a hard stop, hence the detached context:
a signal lets running jobs finish for up to 30 s, then they are cancelled and given 10 s more.

## Tests

`go test ./internal/platform/tasks/riverqueue/...`. Integration tests need `TEST_DB_URL` pointing at a disposable
PostgreSQL server (each test creates and drops its own database) and are skipped otherwise.
