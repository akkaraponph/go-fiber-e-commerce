# Application: shared commerce kernel

`internal/application` holds only the contracts and behavior shared by every bounded context. Each
module under `internal/modules` owns its own domain, ports, services and adapters.

- `domain/commerce`: error sentinels, permission constants, `Actor`, `AuditEvent`, `AuditEntry`.
  Defined once and used by every module and by the HTTP and GraphQL error mappings.
- `ports/commerce`: `Transactor`, `Auditor`, `AuditWriter`, `AuditReader`.
- `services/commerce`: `AuditRecorder` and `ListAudit`.

Dependencies point inward: ports import domain, services import ports and domain, and nothing here
imports a module or an adapter (enforced by `internal/architecture_test.go`).

## Wiring

`internal/platform/database/postgres/transactor.Store` implements `Transactor` (checked in `transactor_test.go`).
`internal/platform/database/postgres/audit.Store` implements `AuditWriter` and `AuditReader`.
`internal/adapters/app.NewInfra` builds the store, transactor, and `service.NewAuditRecorder(audit.Store)` once and
passes them to every module router. The transaction travels in the `context.Context`, so an audit
write joins the caller's transaction and a failed write rolls it back. The route `GET /v1/admin/audit`
is `internal/adapters/http/{handlers,routers}` (`Audit`).
