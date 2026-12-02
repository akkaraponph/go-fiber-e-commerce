# Accounts module (`identity/accounts`)

A small example of primary (driving) and secondary (driven) ports inside one module. `domain/`,
`port/` and `application/` never import an adapter; only the router, `accounts_router.go`, wires both
sides.

| Role | Path |
| --- | --- |
| Domain types (`package domain`) | `domain/` |
| Inbound port `UseCases`, `Registration`; outbound ports `Repository`, `Passwords`, `Mailer`, `OAuthGateway`, `OAuthRepository` (`package port`) | `port/inbound.go`, `port/outbound.go` |
| Use cases (`package application`) | `application/` |
| Primary adapter: HTTP | `adapter/http/` |
| Secondary adapters: Argon2, Google, SMTP | `adapter/{credentials,google,smtp}/` |
| Secondary adapter: PostgreSQL and its GORM model | `adapter/repository/`, `adapter/repository/models/` |
| Composition root | `accounts_router.go` (`New`, `Register`, `RunMailWorker`, `Migrate`) |

## Dependency direction

```text
HTTP handler --> port.UseCases <-- application.Accounts --> port.Repository / Passwords / Mailer / OAuth*
 (primary)         (inbound)            (use cases)                      (outbound)             ^
                                                                                               |
                          repository, credentials, google, smtp (secondary adapters) ----------+
```

`accounts_router.go` builds the secondary adapters and passes them to `application.NewAccountService`,
then hands the resulting `port.UseCases` to the HTTP adapter. Compile-time `var _ port.X = Adapter{}`
assertions in each adapter check conformance. The module uses the shared kernel in
`internal/application` for errors, `Actor`, the transaction and the audit recorder.

## Registration flow

1. `POST /v1/auth/register` reaches `adapter/http`, which decodes the JSON (`first_name`, `last_name`,
   `email`, `username`, `password`, `address`, `phone_number`) into a `port.Registration` command.
2. `application.Accounts.Register` validates and normalizes the input and hashes the password through
   `port.Passwords` (the Argon2 adapter).
3. Inside `Transactor.WithinTransaction` it inserts through `port.Repository` and records an audit
   event; an audit failure rolls the insert back.
4. The returned account omits the password hash.

## Shared transaction mechanism

`internal/platform/database/postgres/transactor.Store` starts a GORM transaction and stores it in the `context.Context` via `postgres.WithTx`. The
repository adapter embeds `postgres.Store` and runs SQL through `postgres.One`, `postgres.Many`, `Exec` and `Change`,
so every call made with the transaction context joins the same transaction; nested `WithinTransaction`
calls use savepoints.

Session, OAuth state and challenge tokens are stored as SHA-256 digests, and refresh tokens are
single-use.
