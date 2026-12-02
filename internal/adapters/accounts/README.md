# Accounts

Accounts domain types, ports and use-case services live under
`internal/application/{domain,ports,services}/accounts`. This directory contains the primary and
secondary I/O adapters plus the composition root that wires them together.

| Role | Path |
| --- | --- |
| Domain types (`package accounts`) | `internal/application/domain/accounts/` |
| Inbound and outbound ports (`package ports`) | `internal/application/ports/accounts/{inbound.go,outbound.go}` |
| Use cases (`package service`) | `internal/application/services/accounts/` |
| Primary adapter: HTTP | `http/` |
| Secondary adapter: Argon2 password hashing | `credentials/` |
| Secondary adapter: PostgreSQL | `repository/` |
| Composition root (uses shared `models.UserModel` for migration) | `module.go` (`New`, `Register`, `Migrate`) |

## Dependency direction

```text
HTTP handler --> accountsports.UseCases <-- accountsservice.Accounts --> accountsports.Repository / Passwords
 (primary)                  (inbound)                 (use cases)                           (outbound)
                                                                                                   ^
                                                                                                   |
                         repository, credentials (secondary adapters) ---------------------------+
```

`module.go` builds the secondary adapters, passes them to `service.NewAccountService`, and gives the
resulting `accountsports.UseCases` to the HTTP adapter. Compile-time interface assertions in each
adapter check conformance. The application packages use the shared commerce kernel in
`internal/application` for errors, `Actor`, transactions and auditing.

## Registration flow

1. `POST /v1/auth/register` reaches `http/`, which decodes JSON (`first_name`, `last_name`, `email`,
   `username`, `password`, `address`, `phone_number`) into an `accountsports.Registration` command.
2. `service.Accounts.Register` validates and normalizes the input and hashes the password through
   `accountsports.Passwords` (the Argon2 adapter).
3. It inserts through `accountsports.Repository` and records an audit event; an audit failure rolls
   the insert back.
4. The returned account omits the password hash.

## Shared transaction mechanism

`internal/platform/database/models` holds the shared table models and SQL schema; accounts migration uses its `UserModel`, whose `TableName()` remains `users`. `internal/platform/database/postgres/transactor.Store` starts a GORM transaction and stores it in the
`context.Context` via `postgres.WithTx`. The repository adapter uses the shared PostgreSQL helpers,
so calls made with the transaction context join the same transaction; nested transactions use
savepoints.

JWT access tokens are signed with HS256 using a required base64-encoded 32-byte `JWT_SIGNING_KEY`.
The app stores access-token digests with sessions for revocation and refresh rotation. Refresh tokens
are random opaque values, stored as SHA-256 digests, and can be used once. Google OAuth, email OTP
and the `emails` outbox are no longer active authentication features. Their legacy tables remain in
the shared schema; existing rows are not modified.
