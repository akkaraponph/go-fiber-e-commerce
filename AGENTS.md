# Agent guidance

## Project overview

This repository is a reference e-commerce application using Go, Fiber v3, GORM and PostgreSQL. It illustrates hexagonal architecture; do not assume the example is production-ready. The root `go.mod` specifies the Go version and dependencies. `architecture.md` and `README.md` provide additional context, but verify behavior against the code.

## Code organization

- `cmd/main.go` initializes configuration, the database and the HTTP server.
- `internal/adapters/app/registration.go` composes the application and registers modules under `/v1`.
- `internal/modules/order` and `internal/modules/shopping_cart` are bounded contexts within one application. Each has domain types, application ports and services, HTTP and persistence adapters, and a `module.go` composition root.
- `internal/core/domain` contains shared domain types; `internal/adapters` contains shared infrastructure, including database setup and migrations. `pkg` contains shared configuration and helpers.
- Keep business rules in domain/application code and infrastructure concerns in adapters. Follow the existing module's interfaces and wiring when adding behavior. Keep persistence models and HTTP details out of domain logic.

## Development and verification

- Use the Go version specified in `go.mod`. Format changed Go files with `gofmt`.
- Run focused tests for affected packages, then `go test ./...` and `go build ./...` when appropriate. CI runs both across the root module; `make test` also enables coverage.
- PostgreSQL integration tests require a disposable database via `TEST_DB_URL`; they skip when it is unset. These tests create an extension and migrate tables, so do not point them at valuable data.
- `make run` starts the application and requires a PostgreSQL connection. Configuration is described in `env-sample` and `pkg/configs`. Do not commit credentials or copy secrets into documentation.
- Database startup can run migrations and reset seed data depending on configuration. Inspect `internal/adapters/database` and the relevant flags before running against an existing database. Compose does not provision PostgreSQL.
- The Makefile's generation targets may install dependencies or require external tools; run them only when the relevant generated code is part of the task. `Dockerfile.worker` refers to a missing worker entry point.

## Changes

- Preserve existing work in the working tree. Keep changes scoped to the request and follow nearby conventions.
- Add or update meaningful tests for changed behavior, including error cases and adapter boundaries where relevant. Report any checks that could not run or integration tests that were skipped.
- For schema changes, inspect GORM models and `internal/adapters/database/migration.go`; consider existing data and transaction behavior. Do not assume AutoMigrate handles every migration safely.
- Fiber v3 uses `fiber.Ctx` as an interface; follow existing handlers and helper signatures. Avoid unrelated dependency upgrades or `go mod tidy` unless required by the change.
