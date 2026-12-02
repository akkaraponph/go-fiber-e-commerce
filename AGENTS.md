# Agent guidance

## Project overview

This repository is a reference e-commerce application using Go, Fiber v3, GORM and PostgreSQL. It illustrates hexagonal architecture; do not assume the example is production-ready. The root `go.mod` specifies the Go version and dependencies. `architecture.md` and `README.md` provide additional context, but verify behavior against the code.

## Code organization

- `cmd/main.go` initializes configuration, the database and the HTTP server.
- `internal/adapters/app/registration.go` composes the application and registers modules under `/v1`.
- `internal/modules` contains the catalog, shopping cart, order, marketing, and reviews bounded contexts, and `internal/core/accounts` hosts the accounts bounded context. Each has domain types, application ports and services, HTTP and persistence adapters, and a `module.go` composition root.
- `internal/core/commerce` contains shared application contracts; `internal/adapters` contains shared infrastructure, including database setup and migrations. `pkg` contains shared configuration and helpers.
- Keep business rules in domain/application code and infrastructure concerns in adapters. Follow the existing module's interfaces and wiring when adding behavior. Keep persistence models and HTTP details out of domain logic.

## Development and verification

- Use the Go version specified in `go.mod`. Format changed Go files with `gofmt`.
- Run focused tests for affected packages, then `go test ./...` and `go build ./...` when appropriate. CI runs both across the root module; `make test` also enables coverage.
- PostgreSQL integration tests require a disposable database via `TEST_DB_URL`; they skip when it is unset. These tests create an extension and migrate tables, so do not point them at valuable data.
- `make run` starts the application and requires a PostgreSQL connection. Configuration is described in `env-sample` and `pkg/configs`. Do not commit credentials or copy secrets into documentation.
- Database startup can run migrations and bootstrap an admin account. Compose provisions PostgreSQL and Mailpit. Keep migration and integration tests pointed at a disposable database.

## Changes

- Preserve existing work in the working tree. Keep changes scoped to the request and follow nearby conventions.
- Add or update meaningful tests for changed behavior, including error cases and adapter boundaries where relevant. Report any checks that could not run or integration tests that were skipped.
- For schema changes, inspect GORM models and `internal/adapters/database/migration.go`; consider existing data and transaction behavior. Do not assume AutoMigrate handles every migration safely.
- Fiber v3 uses `fiber.Ctx` as an interface; follow existing handlers and helper signatures. Avoid unrelated dependency upgrades or `go mod tidy` unless required by the change.
