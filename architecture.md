# Architecture

The API is a modular monolith. Each capability owns a domain, its application use cases, and the adapters that translate between those use cases and external systems.

| Capability | Domain and application | Driving and driven adapters |
| --- | --- | --- |
| Accounts | Registration, authentication, sessions, permissions, profiles, verification, and account linking | Fiber, PostgreSQL, Argon2id, Google OAuth, and SMTP |
| Catalog | Categories, product details, variants, images, quotes, and stock changes | Fiber and PostgreSQL |
| Shopping cart | Cart ownership, editable lines, catalog pricing, and checkout snapshots | Fiber and GORM |
| Orders | Order creation, transitions, checkout, billing, payments, and fulfillment | Fiber, GORM, cart adapter, and simulated payment gateway |
| Marketing | Discount rules, validity windows, and applied-coupon records | Fiber and PostgreSQL |
| Reviews | Verified-purchase checks, product and shipping reviews, and moderation | Fiber and PostgreSQL |

Business rules live under `internal/modules/<module>/application` and `domain`. The HTTP adapters depend on inbound ports or use cases, while persistence and integration adapters implement outbound ports. The domain and application packages import neither Fiber nor GORM. `cmd/main.go` initializes PostgreSQL, the account module and the Fiber server. `internal/adapters/app/registration.go` connects each module to the shared process and forwards its public contracts to modules that use them.

```mermaid
flowchart TD
    Client[HTTP request] --> Handler[Fiber adapter]
    Handler --> UseCase[Application use case]
    UseCase --> Domain[Domain rules]
    UseCase --> Port[Repository port]
    Postgres[PostgreSQL adapter] --> Port
    Postgres --> DB[(PostgreSQL)]
```

## Trace checkout

```mermaid
sequenceDiagram
    participant Order as Order service
    participant Cart as Cart port
    participant Catalog as Catalog port
    participant Coupon as Coupon port
    participant Store as Order repository
    participant Audit as Auditor port
    Order->>Cart: Complete active cart and read lines
    Order->>Catalog: Quote variants and reserve stock
    opt Coupon code supplied
        Order->>Coupon: Calculate active discount
    end
    Order->>Store: Save order
    opt Coupon used
        Order->>Coupon: Record actual discount
    end
    Order->>Store: Save billing and shipping details
    Order->>Audit: Record audit
```

The order service runs this sequence inside `WithinTransaction`. Repository calls use the PostgreSQL transaction carried in the service context. The cart adapter locks its active cart while it builds the snapshot. Order creation locks stock in a stable product order and updates inventory only when enough units are available. A failure rolls back cart completion, stock, order data, discount records, and the audit entry. Cancellation locks the order before changing its state and releases stock in that same transaction.

HTTP handlers use the caller identity established by authentication middleware. Use cases check permissions for administrative writes. Order and cart reads are scoped to their owners, and reviews require a delivered purchase. PostgreSQL constraints also enforce relationships, uniqueness, and nonnegative inventory on new records.

## Boundaries to study

- `shopping_cart/api` exposes a checkout snapshot. `order/adapters/cartclient` translates it into order inputs, including variants.
- `catalog/api` exposes quotes and stock changes. `marketing/api` exposes coupon quote, apply, and cancel operations. Their persistence adapters participate in the order transaction.
- `order/api` exposes purchase and delivery queries to the reviews module.
- `internal/core/commerce` defines the shared transaction, actor, and audit contracts. `internal/adapters/pgstore` implements shared persistence mechanisms and writes audit events.
- The demo payment adapter produces a deterministic reference and has no external side effects. A live payment integration would need its own idempotency and reconciliation flow. Mail delivery uses a local outbox and a bounded SMTP worker. SMTP delivery can be repeated if the worker sends a message and the following database commit fails.


## Shared core admission and dependency rules

Put a concept in `internal/core` only when stable behavior or a contract has demonstrated consumers across modules. Keep module-specific business rules in that module. See the [boundary inventory](docs/2026-12-02-boundary-inventory.md) for current ownership and evidence.

Core and module domain/application packages must not import Fiber, GORM, database drivers, `database/sql`, infrastructure adapters, or module composition roots. Core must not import modules. A module may use another module's public `api` package, not its domain, application, or persistence implementation. Standard library packages (except `database/sql`), UUID and shared core contracts remain available; other third-party imports need an explicit admission decision and checker update. `go test ./internal/architecture` checks direct imports of build-selected production files and includes an allowed and a forbidden fixture; it does not establish runtime or transitive dependency behavior.


## A shared use case: audit

The [registration root](internal/adapters/app/registration.go) passes `pgstore.Store` to [`commerce.ListAudit`](internal/core/commerce/commerce.go), which checks the actor's `audit:read` permission before calling the `AuditReader` interface. The [PostgreSQL adapter](internal/adapters/pgstore/store.go) implements that interface. [Unit tests](internal/core/commerce/commerce_test.go) substitute a fake, verify both authorization failures avoid reads, forward context and pagination, and preserve reader errors. This is a small existing use case, not a general service framework.

## Checkout slice and extension guide

The [HTTP order handler](internal/modules/order/adapters/http/order_handler.go) invokes [`ports.Storefront.CheckoutWithDetails`](internal/modules/order/application/ports/storefront.go) for a request with a body; without a body it calls `Checkout`, which delegates to the same use case. The [Storefront service](internal/modules/order/application/service/storefront.go) invokes [`CartReader.CheckoutActiveCart`](internal/modules/order/application/ports/ports.go), adapted to the cart public API by [cartclient](internal/modules/order/adapters/cartclient/client.go). It uses the [catalog Pricing and Stock interfaces](internal/modules/catalog/api/api.go), [marketing Coupons](internal/modules/marketing/api/api.go), and the order repository to price, reserve, apply discounts and persist. The [order composition root](internal/modules/order/module.go) supplies the adapters, including the [transaction adapter](internal/adapters/transactors/transactor_repo.go). The service opens the transaction; participating database adapters join the context. Module `api` contracts are distinct from adapter persistence models. External payment and SMTP effects cannot be undone by database rollback.

To extend an existing slice, first describe an actual business rule in its [domain](internal/modules/order/domain/order_domain.go) and test it. Add the use-case method to the inbound [ports](internal/modules/order/application/ports/storefront.go), and define any external dependency at the consuming application's outbound port. Implement orchestration in the service and infrastructure in an adapter; wire the adapter in the module composition root and expose it through a driving adapter only if needed. Add focused domain, service and adapter tests, then run the [dependency check](internal/architecture/boundary_test.go). This is a walkthrough, not a claim that a new feature exists.

## GraphQL as a driving adapter

The schema in [`internal/adapters/graphql/schema.graphqls`](internal/adapters/graphql/schema.graphqls) defines a public catalog query. [`handler.go`](internal/adapters/graphql/handler.go) bridges Fiber to gqlgen and forwards Fiber's explicitly supplied user context. The [resolver](internal/adapters/graphql/schema.resolvers.go) converts inputs and invokes the small [`ProductReader` interface](internal/adapters/graphql/resolver.go). The existing [`ports.Catalog`](internal/modules/catalog/application/ports/ports.go) satisfies that interface; the catalog [service](internal/modules/catalog/application/service/service.go) calls its repository, whose PostgreSQL [adapter](internal/modules/catalog/adapters/persistence/repository.go) handles persistence. [Application registration](internal/adapters/app/registration.go) supplies the existing catalog service to both REST and GraphQL. The core and application packages do not depend on Fiber or gqlgen.

GraphQL response fields and errors form their own contract; REST handlers are unchanged. `basePriceMinor` is a decimal string to preserve 64-bit integer values. Gqlgen files `generated.go` and `models_gen.go` are regenerated with `go tool gqlgen generate`; the schema and resolver are the change points. The request carries Fiber's user context, but automatic cancellation on client disconnect is not guaranteed by this bridge.
