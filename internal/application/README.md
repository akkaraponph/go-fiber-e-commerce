# Application: shared commerce kernel

`internal/application` holds the shared commerce kernel and the accounts domain, ports and services.
Other bounded contexts under `internal/modules` own their own domain, ports, services and adapters.

- `domain/commerce`: error sentinels, permission constants, `Actor`, `AuditEvent`, `AuditEntry`.
  Defined once and used by every module and by the HTTP and GraphQL error mappings.
- `ports/commerce`: `Transactor`, `Auditor`, `AuditWriter`, `AuditReader`.
- `services/commerce`: `AuditRecorder` and `ListAudit`.
- `domain/accounts`, `ports/accounts`, `services/accounts`: account types, inbound/outbound contracts
  and account use-case services. They depend on the shared commerce kernel and stay free of I/O,
  framework and database packages.

Dependencies point inward: ports import domain, services import ports and domain. Nothing here imports
a module, adapter, platform package, Fiber, GORM, or database driver (enforced by
`internal/architecture_test.go`). The accounts adapters and composition root are in
`internal/adapters/accounts`.

## Wiring

`internal/platform/database/postgres/transactor.Store` implements `Transactor` (checked in `transactor_test.go`).
`internal/platform/database/postgres/audit.Store` implements `AuditWriter` and `AuditReader`.
`internal/adapters/app.NewInfra` builds the store, transactor, and `service.NewAuditRecorder(audit.Store)` once and
passes them to every module router. The transaction travels in the `context.Context`, so an audit
write joins the caller's transaction and a failed write rolls it back. The route `GET /v1/admin/audit`
is `internal/adapters/http/{handlers,routers}` (`Audit`).
