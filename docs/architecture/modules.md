# Modular monolith and hexagonal modules

The application is one modular monolith made of bounded-context modules under
`internal/modules/<group>/<module>`. A module owns its business rules and its persistence. Each
follows Ports & Adapters and uses only the folders it needs. Add a folder when it earns its place; do
not scaffold empty directories.

```text
internal/modules/<group>/<module>/
├── <module>_router.go  — composition root: builds adapters and services, registers routes
├── domain/             — pure business types and rules
├── port/               — module-owned ports in package port: inbound.go (primary use cases), outbound.go (secondary dependencies), and types.go for contracts shared across directions
├── application/        — use-case orchestration (package application)
├── adapter/            — all I/O
│   ├── http/           — handler.go (a Handler with one method per endpoint, no paths) and routes.go (Routes() []route.Group, no logic)
│   ├── repository/     — database repositories (package repository); models/ holds GORM models
│   ├── <provider>client/ — adapts another module's api/ to a port this module owns
│   └── <integration>/  — small outbound integrations such as payment
├── api/                — published contract other modules may import (interfaces, value types, errors)
├── integrations/       — optional nested bounded contexts for external systems
└── migrations/, seed/  — optional module-owned schema and seed data
```

Groups: `identity/accounts`, `storefront/{catalog,shopping_cart,order}`,
`engagement/{marketing,reviews}`.

## Dependency direction

- `domain/` is pure: no frameworks, database packages or other modules.
- `port/` holds module-owned interfaces and contracts only. Keep primary driving interfaces in `inbound.go`, secondary dependencies in `outbound.go`, and types/errors shared across directions in `types.go` when needed. These files remain in the same `package port`; filenames clarify responsibility but do not enforce dependency direction. The published `api/` remains the contract other modules may import.
- `application/` depends on its own `domain/` and `port/`, never on HTTP, ORM or storage.
- `adapter/` implements or calls ports. Handlers depend on use-case interfaces, not concrete services.
- `<module>_router.go` is the only place that knows both sides. `cmd/main.go` and
  `internal/adapters/app` compose modules and shared infrastructure and hold no business rules.

## Module boundaries

- A module imports another module only through that module's `api/` package.
- The consuming module declares the interface it needs in its own `port/` and adapts the provider's
  `api/` in `adapter/<provider>client/`, injected by the router. See
  [`order/adapter/catalogclient`](../../internal/modules/storefront/order/adapter/catalogclient/client.go).
- Persistence models stay in the module's `adapter/repository/models/` and are never imported elsewhere.
- Asynchronous communication would use domain events published by the module; none exist yet.

## What lives outside modules

`internal/application/{domain,ports,services}/commerce` is the shared kernel: errors, permissions,
`Actor`, the transaction and audit contracts and the audit recorder. Every module may import it; it
imports nothing in `internal/modules`, `internal/adapters`, or `internal/platform`.

`internal/adapters` holds only:

- `app`: process composition. `NewInfra` builds the store, transactor, and audit recorder once;
  `Register` mounts modules; `Migrations` lists module-owned migration steps.
- `http`: everything REST that is not owned by one module:
  - `server`: the Fiber app (CORS, logging, body limit), `Params`, and `ErrorHandler`, which renders every error as `{"error":{"code","message"}}`;
  - `middleware`: request identity and actor locals;
  - `web`: commerce-error to HTTP status mapping and request/response helpers;
  - `route`: the routing contract (`Route`, `Group`, `Mount`). A route table is data; `Mount` registers it in order, applies group middleware through the Fiber group (so it also covers unmatched paths below the prefix), keeps paths exactly as written, and panics at startup on a malformed table;
  - `handlers` and `routers`: the shared kernel's handlers (`Health`, `Audit`) and their route tables (`GET /health`, `GET /v1/admin/audit`).
  Handlers owned by a single module stay in that module's `adapter/http`, split the same way.
- `graphql` and `graphql/clients`: a transport spanning modules. It owns its ports and view types;
  `clients` adapts the catalog and order `api/` packages to them.

`internal/platform/tasks/riverqueue` is the River background-job adapter (clients, lifecycle, transactional `Enqueue`, migration step); see its [README](../../internal/platform/tasks/riverqueue/README.md).

`internal/platform/database` owns the connection and migration runner. Modules contribute `Migrate` steps; `schema.sql` stays shared. Its `postgres` package supplies `Store`, context transaction selection, query helpers, and PostgreSQL error translation; `postgres/transactor` and `postgres/audit` implement the shared kernel transaction and audit ports. Platform database packages do not import modules. Module repositories and composition may import platform infrastructure; module domain, port, application, and the shared kernel may not. `internal/shared` remains framework-independent.

Anything used by exactly one module belongs in that module's `adapter/`.

## Enforcement

`internal/architecture_test.go` runs `go list` and fails on a forbidden direct import: a module's
`domain`/`port`/`application` importing a framework, database driver, `internal/platform` or `internal/adapters`; a module
importing another module's non-`api` package; the shared REST `route`/`handlers`/`routers` importing a module (and `route` importing anything in the repository); the kernel importing modules, adapters, platform or database frameworks; platform database importing modules; the GraphQL
transport importing a module; or a persistence model imported outside its module.
