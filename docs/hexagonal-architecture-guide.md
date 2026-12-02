# Hexagonal architecture in this Go project

This guide explains how a request moves through the project's Go code. It is for readers who are new to hexagonal architecture or this repository.

## The short version

The project is a modular monolith: one Go application contains several business modules, such as catalog, shopping cart, and orders. Each module keeps its business use cases behind interfaces. HTTP, GraphQL, PostgreSQL, and other integrations connect to those interfaces through adapters.

The hexagon is a way to picture that boundary. It does not mean the project runs as separate services. The application is assembled into one process by the composition code.

![Hand-drawn overview of the checkout hexagon](hexagonal-architecture.png)

The picture is a logical view of the checkout flow. It does not describe deployment or network topology.

## Find each part in the code

| Part | What it does | Example in this project |
| --- | --- | --- |
| Driving adapter | Accepts an outside request and translates it into an application call. | [Order HTTP handler](../internal/modules/storefront/order/adapter/http/order_handler.go), [GraphQL handler](../internal/adapters/graphql/handler.go) |
| Application service | Runs a use case and coordinates the work it needs. | [Catalog service](../internal/modules/storefront/catalog/application/service.go), [Storefront service](../internal/modules/storefront/order/application/storefront.go) |
| Domain | Holds business concepts and rules for its module. | [Order domain](../internal/modules/storefront/order/domain/order_domain.go) |
| Port | Names a capability the caller needs, using Go interfaces. | [Storefront and repository ports](../internal/modules/storefront/order/port/storefront.go), [catalog ports](../internal/modules/storefront/catalog/port/ports.go) |
| Driven adapter | Connects a port to storage or another system. | [Order persistence adapter](../internal/modules/storefront/order/adapter/repository/order_repository.go), [cart client adapter](../internal/modules/storefront/order/adapter/cartclient/client.go), [PostgreSQL store](../internal/platform/database/postgres/store.go) |
| Composition | Creates concrete services and adapters, then connects them. | [Order module](../internal/modules/storefront/order/order_router.go), [application registration](../internal/adapters/app/registration.go) |

An interface is a small contract. For example, the order service can ask for a cart checkout snapshot through its `CartReader` contract. The `cartclient` adapter translates that call to the shopping cart module's public API. The order service does not need to know how the cart stores its rows.

## Example 1: GraphQL reads products

REST and GraphQL expose the same catalog service. The GraphQL resolver calls the read capability supplied at startup and maps the catalog result into schema types. Catalog writes use the REST adapter.

```mermaid
sequenceDiagram
    participant Client
    participant Fiber as Fiber GraphQL handler
    participant gqlgen as gqlgen resolver
    participant Catalog as Catalog service
    participant Persistence as Catalog persistence adapter
    Client->>Fiber: POST /v1/graphql
    Fiber->>gqlgen: Parse and execute query
    gqlgen->>Catalog: Products(category, limit, offset)
    Catalog->>Persistence: Products(...) through repository interface
    Note over Persistence: Query PostgreSQL
    Persistence-->>Catalog: Catalog products
    Catalog-->>gqlgen: Catalog products
    gqlgen-->>Client: Selected GraphQL fields
```

Here is where to follow the code:

1. [`registration.go`](../internal/adapters/app/registration.go) mounts `POST /v1/graphql` and passes the catalog and order services to the GraphQL adapter.
2. [`handler.go`](../internal/adapters/graphql/handler.go) configures gqlgen and bridges the request from Fiber.
3. [`resolver.go`](../internal/adapters/graphql/resolver.go) defines the `ProductReader` capability; [`schema.resolvers.go`](../internal/adapters/graphql/schema.resolvers.go) validates the query inputs and calls it.
4. The catalog service's `Products` method calls its repository interface.
5. [`catalog_router.go`](../internal/modules/storefront/catalog/catalog_router.go) wires the service to the persistence adapter. The adapter uses the shared PostgreSQL store.

The schema is in [`schema.graphqls`](../internal/adapters/graphql/schema.graphqls). The `basePriceMinor` field is a decimal string, so large 64-bit prices are not narrowed to GraphQL's 32-bit `Int` type. The public endpoint and a runnable query are in the [README](../README.md#graphql-catalog-and-checkout).

## Example 2: checkout crosses modules

Checkout shows why the application is split into modules. The order service coordinates a purchase, while catalog, shopping cart, and marketing keep ownership of their own behavior and data.

```mermaid
sequenceDiagram
    participant Client
    participant HTTP as Order HTTP handler
    participant Order as Storefront service
    participant Cart as Shopping cart contract
    participant Catalog as Catalog contract
    participant Marketing as Coupon contract
    participant Repo as Order repository and audit contracts
    participant Tx as Transaction adapter
    Client->>HTTP: POST /v1/orders/checkout
    HTTP->>Order: Checkout with owner and options
    Order->>Tx: WithinTransaction(ctx, work)
    Note over Order,Tx: The callback receives a context carrying the transaction
    Order->>Cart: Complete cart and read lines
    Order->>Catalog: Quote items and reserve stock
    opt Coupon supplied
        Order->>Marketing: Quote and apply discount
    end
    Order->>Repo: Save order and details
    Order->>Repo: Record audit event
    Tx-->>Order: Commit on success, otherwise roll back
    Order-->>HTTP: Order or error
    HTTP-->>Client: HTTP response
```

The [REST order handler](../internal/modules/storefront/order/adapter/http/order_handler.go) calls the `Storefront` interface. The [GraphQL checkout resolver](../internal/adapters/graphql/schema.resolvers.go) calls the same service through its `CartCheckout` interface. It requires a caller ID from the shared authentication middleware and supports pickup with an optional coupon. The [Storefront service](../internal/modules/storefront/order/application/storefront.go) owns the checkout workflow and opens a transaction. The [cart contract](../internal/modules/storefront/order/port/ports.go), [catalog API](../internal/modules/storefront/catalog/api/api.go), and [coupon API](../internal/modules/engagement/marketing/api/api.go) let it work with other modules without reading their tables directly. The adapters use the transaction carried in the context, so participating database writes can commit or roll back together. A database rollback cannot undo an external side effect.

Read the [architecture reference](../architecture.md#trace-checkout) for more detail about locking, stock reservation, and transaction behavior.

## What belongs in `internal/application`?

The [audit recorder](../internal/application/services/commerce/audit.go) is a shared capability used by accounts, catalog, marketing, orders, and reviews. Its job is to validate the actor ID, entity ID, entity type, and action, then pass the event and the caller's transaction context to an `AuditWriter`. The [PostgreSQL audit adapter](../internal/platform/database/postgres/audit/audit.go) writes the event to `change_logs`. If the write fails, the calling use case can return the error and roll back its transaction.

The [audit read use case](../internal/application/services/commerce/audit.go) checks the actor's `audit:read` permission before reading through `AuditReader`. The two interfaces let the shared application tests exercise recording and reading without a database.

A module still decides its own business rules. Catalog decides whether a product can be changed; order decides whether an order can move to its next state. Shared application code is appropriate when multiple modules need the same stable behavior or contract. A rule used by only one module belongs with that module.

## How dependencies point

At runtime, a request travels from an adapter to an application service, which calls the capabilities it needs. In source code, the service depends on interfaces, not on a concrete database implementation. A PostgreSQL adapter supplies the interface implementation when the application is composed.

```mermaid
flowchart LR
    Client[Client] --> Driving[HTTP or GraphQL adapter]
    Driving --> UseCase[Module application service]
    UseCase --> Domain[Module domain rules]
    UseCase --> Port[Port: interface the service needs]
    Adapter[PostgreSQL or integration adapter] -. implements .-> Port
    Compose[Composition code] -. supplies adapter .-> UseCase
```

These dependency boundaries are architectural guidelines in this project; they are not currently enforced by an automated dependency checker.

## A path for adding a feature

1. Start in the module that owns the business behavior.
2. Put state rules in that module's domain and coordinate the use case in its application service.
3. Define an interface for each external capability the service needs.
4. Write an adapter that implements the interface, such as a database repository or a client for another module's public API.
5. Wire the service and adapters in the module's composition code. Mount an HTTP or GraphQL entry point only when clients need it.
6. Test the rule and service with fakes, then test adapter and transaction behavior at the appropriate integration boundary.

For the detailed checkout trace and GraphQL setup, continue with the [architecture reference](../architecture.md) and [project README](../README.md).
