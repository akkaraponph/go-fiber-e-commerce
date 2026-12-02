# Architecture

## Overview

This repository is a Go modular monolith built around Fiber v3 and Hexagonal Architecture (Ports and Adapters). It is one application and one Go module. Business capabilities are organized under `internal/modules/`; HTTP, database, and other external integrations are adapters around the application core.

Each module under `internal/modules/<name>` follows the same hexagonal layout:

```text
<name>/
  module.go                 # Register(router, db): wires adapters -> service
  domain/                   # entities (no Fiber/HTTP types)
  application/
    ports/                  # inbound service interface + outbound repository interface
    service/                # use cases implementing the inbound port
  adapters/
    http/                   # Fiber driving adapter
    persistence/            # GORM driven adapter
```

Routes (all under `/v1`, all require an identity):

- Orders: `POST /orders`, `GET /orders`, `GET /orders/:id`, `POST /orders/:id/cancel`, `POST /orders/checkout`.
- Carts: `POST /carts`, `GET /carts/:id`, `POST /carts/:id/items`.

Conventions:

- **Identity:** handlers take the caller from `middleware.UserID`, never from the request body; resources owned by someone else answer 404. Real authentication does not exist yet: with `APP_ENV=development` and `DEV_AUTH=true` the `X-User-ID` header is trusted; otherwise protected routes answer 401. Development mode must be isolated from untrusted clients.
- **Money:** integer minor units (`*_minor`, `total_amount`).
- **Order status:** `pending -> paid | cancelled`, `paid -> shipped -> delivered`; invalid moves answer 409 (`domain.Order.Transition`).
- **Cross-module call:** checkout uses the cart module's public contract `shopping_cart/api` (`Checkout`), adapted by `order/adapters/cartclient`. Order never imports cart domain or adapters. Both modules' repositories join the transaction carried in `ctx` (`internal/adapters/transactors`), so cart completion and order creation commit or roll back together.
- **Domain:** plain Go types; GORM models and mappers live in each module's `adapters/persistence`, and the migration list uses those models.
- **Errors:** rendered as `{"error":{"code","message"}}` by `configs.ErrorHandler`.
- **Tests:** repository and end-to-end tests run when `TEST_DB_URL` points at a disposable Postgres.

## Runtime shape

```mermaid
flowchart LR
    Client[HTTP client] --> Http[Fiber v3 HTTP server]
    Http --> Routes[HTTP router and /v1 route group]
    Routes --> App[Application registration]
    App --> Order[Order module]
    App --> Cart[Shopping cart module]
    App --> Other[Other domain packages]
    App --> DBAdapter[PostgreSQL adapter]
    DBAdapter --> DB[(PostgreSQL)]
    Config[Environment and .env configuration] --> Http
    Config --> DBAdapter
```

The diagram shows intended module composition. In the current code, `AppContainer` creates the `/v1` route group but does not register module handlers. The order and shopping-cart modules are not yet connected to the running request path or database migration list.

## Repository boundaries

| Path | Responsibility | Current contents |
| --- | --- | --- |
| `cmd/main.go` | Composition root and process startup | Builds Fiber, opens the database, registers the app, and starts the listener. |
| `internal/adapters/app` | Application composition | Creates the `/v1` group and router wrapper; feature registration is currently a placeholder. |
| `internal/adapters/http/routers` | HTTP routing adapter | Wraps a Fiber router; feature routes are not yet defined here. |
| `internal/adapters/database` | PostgreSQL and GORM adapter | Opens a connection from `DB_URL`; optionally runs migrations and seeders. |
| `internal/core/domain` | Shared domain types | Base model and domain packages that have not yet been moved into feature modules. |
| `internal/modules/order` | Order bounded context | Order, item, inventory, billing, and shipping models; protobuf source definitions under `adapters/proto`. |
| `internal/modules/shopping_cart` | Shopping-cart bounded context | Cart and cart-item models. |
| `pkg/configs` | Runtime configuration and Fiber setup | Loads `.env`/environment values and constructs Fiber middleware. |
| `pkg/helpers`, `pkg/utils`, `pkg/logs` | Shared supporting code | HTTP helpers, pagination, conversions, and logging utilities. |

All code under `internal/` belongs to the root Go module. These modules are packages within one process, not independently deployed services or nested Go modules.

## Module design

Each business capability should keep its domain rules and use cases within its own `internal/modules/<capability>` boundary. Its adapters translate to and from external systems. The dependency direction should point inward:

```text
delivery adapter (HTTP, gRPC, jobs)
                  ↓
        module application/use cases
                  ↓
             module domain
                  ↑
       driven adapters (database, external APIs)
```

Domain and application packages should not depend on Fiber, GORM, or transport-specific types. Define ports close to the use case that needs them; implement those ports in adapters and connect them in the composition root (`internal/adapters/app` or `cmd/main.go`). Keep cross-module calls behind narrow exported use cases or contracts rather than sharing another module's persistence details.

## Startup and request flow

1. `cmd/main.go` reads configuration through `pkg/configs` and constructs the Fiber app.
2. Fiber installs request logging and CORS middleware. The configured body limit is 200 MiB.
3. The database adapter opens PostgreSQL using `DB_URL`. When enabled, migration and seeding flags control startup database work.
4. `AppContainer` registers the `/v1` group and router. Feature routes should be composed here as module adapters are implemented.
5. Fiber listens on the configured `APP_PORT`.

At present, the `/v1` group has no feature endpoints. A request therefore does not yet reach the order or shopping-cart models through an implemented use case.

## Persistence and configuration

- PostgreSQL is the active relational persistence target, accessed through GORM's PostgreSQL driver.
- `DB_URL` supplies the database connection string. `DB_RUN_MIGRATION` and `DB_RUN_SEEDER` control optional startup initialization.
- The current migration code creates the `uuid-ossp` extension and auto-migrates the user model only. Order and shopping-cart models are not included yet.
- Configuration is loaded by Viper from a discovered `.env` file and environment variables. `env-sample` is the example configuration file.
- `docker-compose.yaml` defines the application and Kafka/Zookeeper containers. The Go code currently has no demonstrated Kafka producer/consumer wiring in the application composition path.

## Build and deployment shape

Build and deploy the root application as one artifact. The root `Dockerfile` builds `./cmd/main.go`; module packages are compiled into that same binary when imported by the composition root. There are no longer standalone order or shopping-cart service modules. Kafka and Zookeeper remain separate infrastructure containers in the Compose configuration.

The repository currently declares Go `1.27.4` and Fiber `v3.7.0` in the root `go.mod`; see that file for the complete dependency set.

## Current gaps and evolution

The modular-monolith layout is in place for order and shopping cart, but the modules are not complete vertical slices yet. A practical next sequence is:

1. Add application/use-case packages and define the ports each capability needs.
2. Implement persistence adapters within each module and connect them to the shared PostgreSQL connection.
3. Register each module's HTTP routes and dependencies from the application composition root.
4. Add module-owned migrations and tests, and decide how shared entities such as products and users are referenced across boundaries.
5. Keep infrastructure such as Kafka optional until a concrete event flow is implemented and wired.

Until these pieces are connected, treat the module directories as domain foundations and architecture examples, not as complete order or cart functionality.
