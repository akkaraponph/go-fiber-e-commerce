# Architecture

The API is a modular monolith. Each capability owns a domain, its application use cases, and the adapters that translate between those use cases and external systems.

| Capability | Domain and application | Driving and driven adapters |
| --- | --- | --- |
| Accounts | Registration, authentication, sessions, permissions, profiles, verification, and account linking | Fiber, PostgreSQL, Argon2id, Google OAuth, and SMTP |
| Catalog | Categories, product details, variants, images, quotes, and stock changes | Fiber REST, gqlgen, and PostgreSQL |
| Shopping cart | Cart ownership, editable lines, catalog pricing, and checkout snapshots | Fiber and GORM |
| Orders | Order creation, transitions, checkout, billing, payments, and fulfillment | Fiber REST, gqlgen, GORM, cart adapter, and simulated payment gateway |
| Marketing | Discount rules, validity windows, and applied-coupon records | Fiber and PostgreSQL |
| Reviews | Verified-purchase checks, product and shipping reviews, and moderation | Fiber and PostgreSQL |

Each bounded context is a hexagon under `internal/modules/<group>/<module>` (`domain/`, `port/`, `application/`, `adapter/`, a published `api/`, and a `<module>_router.go` composition root); accounts is `identity/accounts`. The conventions and dependency rules are in [`docs/architecture/modules.md`](docs/architecture/modules.md), and the rules are enforced by `internal/architecture_test.go`. The HTTP adapters depend on inbound ports or use cases, while persistence and integration adapters implement outbound ports. The domain and application packages import neither Fiber nor GORM. `cmd/main.go` initializes PostgreSQL, the account module and the Fiber server. `internal/adapters/app/registration.go` connects each module to the shared process and forwards its public contracts to modules that use them.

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

- `shopping_cart/api` exposes a checkout snapshot. `order/adapter/cartclient` translates it into order inputs, including variants.
- `catalog/api` exposes quotes and stock changes. `marketing/api` exposes coupon quote, apply, and cancel operations. Their persistence adapters participate in the order transaction.
- `order/api` exposes purchase and delivery queries to the reviews module.
- `internal/application/domain/commerce` defines the shared errors, permissions, actor and audit data; `ports/commerce` declares the transaction and audit contracts; `services/commerce` implements the audit recorder. `internal/platform/database/postgres/audit` (over `internal/platform/database/postgres`) supplies the PostgreSQL audit reader and writer.
- The demo payment adapter produces a deterministic reference and has no external side effects. A live payment integration would need its own idempotency and reconciliation flow. Mail delivery uses a local outbox and a bounded SMTP worker. SMTP delivery can be repeated if the worker sends a message and the following database commit fails.


## Shared application admission and dependency rules

Put a concept in `internal/application` only when stable behavior or a contract has demonstrated consumers across modules. Keep module-specific business rules in that module. The examples below show current ownership and dependency direction.

Shared application and module domain/application packages must not import Fiber, GORM, database drivers, `database/sql`, infrastructure adapters, platform infrastructure, or module composition roots. The shared application layer must not import modules. A module may use another module's public `api` package, not its domain, application, or persistence implementation. Standard library packages (except `database/sql`), UUID and shared application contracts remain available; other third-party imports need an explicit admission decision. The dependency checker in `internal/architecture_test.go` enforces direct-import boundaries, including platform database isolation.


## Shared audit recording and reading

Accounts, catalog, marketing, orders, and reviews receive the shared [`AuditRecorder`](internal/application/services/commerce/audit.go) through their existing `Auditor` interface. Each module chooses the events to record and supplies the action, entity type, IDs, and any description. The recorder requires a nonzero actor ID and entity ID and a nonblank entity type and action. It forwards the event with the original context through `AuditWriter`.

The [PostgreSQL audit store](internal/platform/database/postgres/audit/audit.go) runs over the shared [`postgres.Store`](internal/platform/database/postgres/store.go), so it uses the transaction carried in that context and gets the audit row ID and timestamp from database defaults. The module opens the transaction and returns any recording error so the transaction can roll back. For example, the [catalog write helper](internal/modules/storefront/catalog/application/service.go) calls the recorder after a successful catalog write, such as creating a category.

For reads, the [audit handler](internal/adapters/http/handlers/audit.go) and [route table](internal/adapters/http/routers/audit.go), mounted by the [registration root](internal/adapters/app/registration.go), calls [`ListAudit`](internal/application/services/commerce/audit.go), which requires the actor's `audit:read` permission before calling `AuditReader`. The same `audit.Store` implements both persistence ports. The recorder unit tests substitute a writer, and the [app integration test](internal/adapters/app/audit_integration_test.go) checks recorded events from catalog and accounts.

## Checkout slice and extension guide

The [HTTP order handler](internal/modules/storefront/order/adapter/http/order_handler.go) invokes [`ports.Storefront.CheckoutWithDetails`](internal/modules/storefront/order/port/storefront.go) for a request with a body; without a body it calls `Checkout`, which delegates to the same use case. The [Storefront service](internal/modules/storefront/order/application/storefront.go) invokes [`CartReader.CheckoutActiveCart`](internal/modules/storefront/order/port/ports.go), adapted to the cart public API by [cartclient](internal/modules/storefront/order/adapter/cartclient/client.go). It uses the [catalog Pricing and Stock interfaces](internal/modules/storefront/catalog/api/api.go), [marketing Coupons](internal/modules/engagement/marketing/api/api.go), and the order repository to price, reserve, apply discounts and persist. The [order composition root](internal/modules/storefront/order/order_router.go) supplies the adapters, including the [PostgreSQL transactor](internal/platform/database/postgres/transactor/transactor.go) as the transaction adapter. The service opens the transaction; participating database adapters join the context. Module `api` contracts are distinct from adapter persistence models. External payment and SMTP effects cannot be undone by database rollback.

To extend an existing slice, first describe an actual business rule in its [domain](internal/modules/storefront/order/domain/order_domain.go) and test it. Add the use-case method to the inbound [ports](internal/modules/storefront/order/port/storefront.go), and define any external dependency at the consuming application's outbound port. Implement orchestration in the service and infrastructure in an adapter; wire the adapter in the module composition root and expose it through a driving adapter only if needed. Add focused domain, service and adapter tests. This is a walkthrough, not a claim that a new feature exists.

## GraphQL as a driving adapter

The [schema](internal/adapters/graphql/schema.graphqls) defines a public catalog query and an authenticated pickup checkout mutation. [Application registration](internal/adapters/app/registration.go) supplies the same catalog and order services to REST and GraphQL. The GraphQL adapter declares the narrow [`ProductReader` and `CartCheckout` interfaces](internal/adapters/graphql/resolver.go) it needs.

For checkout, the [Fiber handler](internal/adapters/graphql/handler.go) passes the caller ID established by authentication middleware to gqlgen through the request context. The [resolver](internal/adapters/graphql/schema.resolvers.go) requires this identity before invoking the order application port. The order service owns pricing, stock, coupon rules, and the transaction described in [Trace checkout](#trace-checkout). The resolver projects the resulting order into GraphQL fields and translates application errors into GraphQL error codes.

Monetary fields such as `basePriceMinor` and `totalMinor` use decimal strings to preserve 64-bit integer values. Run `go tool gqlgen generate` from the project root to regenerate `generated.go` and `models_gen.go` using `gqlgen.yml`.

The bridge forwards the supplied Fiber context and caps execution at a 15-second deadline for operations that observe context cancellation. Fiber's fasthttp request context does not signal individual client disconnects. The adapter test closes a real TCP connection while a resolver is waiting and verifies that the resolver exits at its context deadline.
