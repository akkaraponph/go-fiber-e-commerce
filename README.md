# Go Fiber e-commerce

A runnable learning project that implements the supplied e-commerce ER diagram as a Go modular monolith. It uses Fiber v3 for HTTP, PostgreSQL for persistence, and hexagonal architecture to keep use cases independent of those adapters.

## Run the example

1. Install Docker with the Compose plugin. Copy `env-sample` to `.env`. Set `JWT_SIGNING_KEY` to a fresh base64-encoded 32-byte key (`openssl rand -base64 32`), keep that key stable and private, then set `BOOTSTRAP_ADMIN_EMAIL`, `BOOTSTRAP_ADMIN_USERNAME`, and `BOOTSTRAP_ADMIN_PASSWORD`. Use a password with at least 12 characters.
2. From the project folder, start PostgreSQL and the API.

   ```sh
   docker compose up --build -d
   curl -f http://127.0.0.1:8080/health
   ```

3. Run the end-to-end demo with Python 3. The script prompts for the admin credentials and prints the delivered order, payment amount, and published review count.

   ```sh
   python3 scripts/demo.py
   ```

For local Go development, use Go **1.27.4**. Start PostgreSQL with `docker compose up -d db`, then run `go run ./cmd`. The values in `env-sample` point to the Compose services on localhost. The bootstrap process creates the admin once and leaves its account and password intact on subsequent starts.

The Makefile provides shortcuts for common development tasks. Run `make help` to list them. Typical local development commands are:

```sh
cp env-sample .env        # configure the local app and database
make deps-up              # start supporting services
make run                  # run the API
```

Background jobs use River on PostgreSQL; its tables are created with the other migrations when `DB_RUN_MIGRATION=true`, otherwise run `make river-migrate`. See [`internal/platform/tasks/riverqueue`](internal/platform/tasks/riverqueue/README.md).

Use `make integration TEST_DB_URL='postgres://…'` only with a disposable PostgreSQL database; integration tests migrate tables and install the `uuid-ossp` extension.

On macOS, `make cache-info` shows the active Go cache paths (usually under `~/Library/Caches/go-build` and `~/go/pkg/mod`). `make clean-go-cache` clears the Go build, test, fuzz, and downloaded module caches for the current Go environment. Go will rebuild or download them again as needed; clearing the module cache can make the next build slower. `make clean-all` also removes this repository's build and coverage artifacts.

## Explore the API

Requests with JSON bodies use `Content-Type: application/json`. Send `Authorization: Bearer <access_token>` for authenticated calls. Signed HS256 JWT access tokens expire in 15 minutes. Refresh tokens expire in 30 days, rotate on use, and retire the previous access token. Pagination uses `limit` and `offset`.

| Area | Endpoints under `/v1` |
| --- | --- |
| Accounts | `POST /auth/register`, `POST /auth/login`, `POST /auth/refresh`, `POST /auth/logout`, `GET /me`, `GET /me/profile`, `PUT /me/profile` |
| Roles and audit | `GET /admin/roles`, `PUT /admin/users/:id/role`, `GET /admin/audit` |
| GraphQL | `POST /graphql` (public product queries and authenticated pickup checkout) |
| Catalog | `GET /categories`, `POST /categories`, `GET /products`, `GET /products/:id`, `POST /products`, `PUT /products/:id`, `DELETE /products/:id` |
| Product options and stock | `POST /products/:id/images`, `POST /products/:id/variants`, `POST /products/:id/inventory/adjustments` |
| Cart | `POST /carts`, `GET /carts/active`, `GET /carts/:id`, `POST /carts/:id/items`, `PUT /carts/:id/items/:item`, `DELETE /carts/:id/items/:item` |
| Orders and payment | `POST /orders/checkout`, `POST /orders`, `GET /orders`, `GET /orders/:id`, `GET /orders/:id/details`, `POST /orders/:id/cancel`, `POST /orders/:id/payments` |
| Fulfillment | `GET /admin/orders?status=paid`, `POST /orders/:id/ship`, `POST /orders/:id/deliver` |
| Discounts | `GET /admin/coupons`, `POST /admin/coupons`, `DELETE /admin/coupons/:id` |
| Reviews | `GET /products/:id/reviews`, `POST /products/:id/reviews`, `GET /orders/:id/shipping-review`, `POST /orders/:id/shipping-review`, `GET /admin/reviews/:kind`, `PUT /admin/reviews/:kind/:id/status` |

### Exercise specific features

- **Checkout.** Post an empty body for pickup, or send `coupon_code`, `billing`, and `shipping` as in the demo script. Direct purchases use the same options plus `items` containing `product_id`, optional `variant_id`, and `quantity`. The server prices every line and reserves inventory. All values are in integer minor units. Standard shipping costs 500 minor units and requires an address. Pickup is free. Coupons discount merchandise and accept either whole percentages or fixed minor units.
- **Fulfillment.** Customers pay with `{"method":"demo"}`. The payment adapter simulates capture. Staff can then ship and deliver the order. Standard shipping requires a tracking number. A pending order can be cancelled, which releases its reserved stock.
- **Roles.** Registration assigns the customer role. Admins can assign `customer`, `seller`, or `admin` with `{"role_id":"seller"}`. In this single-store example sellers manage the shared catalog and fulfillment. Admins also manage role assignments, coupons, and review moderation. Admin audit entries record key mutations.

## Learn from the implementation

New to the code structure? Start with the [hexagonal architecture guide](docs/hexagonal-architecture-guide.md), then use the [architecture walkthrough](architecture.md) to trace checkout in detail. The [original ER reference](docs/erd-reference.md) beside the [SQL schema](internal/platform/database/models/schema.sql) shows how the source model maps to code.

[Open the supplied ER diagram](docs/exclusive-e-comerse-example.svg)

Here are the main adaptations to the source model.

| ER entities | Persistence and behavior |
| --- | --- |
| User, UserProfile, UserRole, UserPermission | `users`, `user_profiles`, `user_roles`, `user_permissions`. UUID account IDs and text role IDs follow the starter data. Roles hold permission grants with effective dates. |
| RefreshToken | Hashed app sessions use `refresh_tokens`; access JWT digests are stored there for revocation and refresh rotation. Legacy OAuth tables remain in the schema and are not used by the application. |
| Email, OTP | Legacy `emails` and `otps` tables remain in the schema; the application no longer sends verification codes or uses OTP authentication. Existing rows are left untouched. |
| Category, Product, ProductImage, ProductVariant, Inventory | `categories`, `products`, `product_images`, `product_variants`, `inventories`. Products have an explicit base price. Variants add a price adjustment and share product-level stock. |
| Cart, CartItem, Order, OrderItem | `carts`, `cart_items`, `orders`, `order_items`. Order items retain the purchased variant and price. The aggregate stores subtotal, discount, shipping, and total. |
| BillingInfo, ShippingInfo, Payment | `billing_infos`, `shipping_infos`, `payments`. Details are stored against their order. Each order has at most one captured demo payment. |
| Coupon, AppliedCoupon | `coupons`, `applied_coupons`. Each order can use one coupon, and its discount is stored with the order. |
| Review, ShippingReview, ChangeLogs | `reviews`, `shipping_reviews`, `change_logs`. Customers review delivered purchases, and staff moderate submissions. |

The migration upgrades the starter's UUID-backed tables. It keeps pre-existing cart and order rows readable even if they reference development-only IDs. PostgreSQL enforces the new foreign keys on future writes. If old accounts have duplicate emails or usernames after lowercasing, resolve those duplicates before applying the migration.

## Verify

```sh
go build ./...
go test ./...
```

To include PostgreSQL tests, point `TEST_DB_URL` at a disposable database and run the suites serially. Tests create schemas and install the PostgreSQL `uuid-ossp` extension.

```sh
docker compose exec -T db createdb -U commerce commerce_test
TEST_DB_URL='postgres://commerce:local-commerce@127.0.0.1:5432/commerce_test?sslmode=disable' go test -p 1 -count=1 ./...
```


## Hexagonal architecture in Go

![Hand-drawn overview of the checkout hexagon](docs/hexagonal-architecture.png)

Request arrows show calls; source dependencies point toward interfaces and business rules.

The [HTTP handler](internal/modules/storefront/order/adapter/http/order_handler.go) calls the [Storefront port](internal/modules/storefront/order/port/storefront.go); the [service](internal/modules/storefront/order/application/storefront.go) uses a [cart port](internal/modules/storefront/order/port/ports.go), [catalog](internal/modules/storefront/catalog/api/api.go), [coupon](internal/modules/engagement/marketing/api/api.go), repository and transaction contracts. [Composition](internal/modules/storefront/order/order_router.go) connects concrete adapters. The shared [audit recorder](internal/application/services/commerce/audit.go) validates common fields for audited writes across modules. Each module chooses the actions it records and passes its transaction context through to the PostgreSQL writer. See the [checkout walkthrough and audit wiring](architecture.md).

### GraphQL catalog and checkout

The same server handles GraphQL at `POST /v1/graphql`. With the application running, list products without a token.

```sh
curl -sS http://localhost:8080/v1/graphql \
  -H 'Content-Type: application/json' \
  -d '{"query":"{ products(limit: 20, offset: 0) { id name basePriceMinor } }"}'
```

For example, if the database contains a product named `Bag`, the response has this shape (ID and data are examples):

```json
{"data":{"products":[{"id":"550e8400-e29b-41d4-a716-446655440000","name":"Bag","basePriceMinor":"1000"}]}}
```

An empty catalog returns `{"data":{"products":[]}}`. Prices are decimal strings in minor units, preserving 64-bit values. `categoryId` is an optional UUID; `limit` defaults to 20 and accepts 1–100, and `offset` defaults to 0 and must be nonnegative. Explicit null pagination is invalid. Query validation errors use `BAD_USER_INPUT`. Unexpected application errors are masked as `INTERNAL`.

To exercise the checkout mutation, sign in as a customer and add at least one item to the active cart using the cart endpoints above. Set `ACCESS_TOKEN` to the customer's token.

```sh
curl -sS http://localhost:8080/v1/graphql \
  -H "Authorization: Bearer ${ACCESS_TOKEN}" \
  -H 'Content-Type: application/json' \
  -d '{"query":"mutation { checkout { id status subtotalMinor discountMinor totalMinor } }"}'
```

Supply `checkout(couponCode: "LEARN10")` if that coupon exists and is active. The mutation checks out the caller's own cart for pickup and returns a pending order. REST checkout supports billing and delivery options. GraphQL totals are decimal strings in minor units. A successful response's order ID also works with `GET /v1/orders/:id`.

Check the response's GraphQL `errors` array even when HTTP returns 200. Missing identity produces `UNAUTHENTICATED`, an empty or missing active cart produces `CART_EMPTY`, and insufficient stock produces `CONFLICT`. An invalid bearer token still receives HTTP 401 from the shared middleware before GraphQL runs.

The endpoint limits bodies to 1 MiB, operation complexity to 1000, and each operation to one checkout field. GraphQL work has a 15-second context deadline. Fiber does not signal individual client disconnects through this bridge, so an order can commit after a client disconnects. Check the order list if the checkout response is lost.

Regenerate the bindings after changing the schema with `go tool gqlgen generate`; run `go test ./internal/adapters/graphql`, `go test ./...` and `go build ./...`. PostgreSQL integration checks need a disposable database via `TEST_DB_URL` (see above). `gqlgen.yml` points to `internal/adapters/graphql/schema.graphqls`. Edit the schema and resolver implementation in `schema.resolvers.go`, then regenerate `generated.go` and `models_gen.go`.
