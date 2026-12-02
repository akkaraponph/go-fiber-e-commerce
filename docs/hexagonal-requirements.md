# Hexagonal e-commerce example: requirements draft

Date: 2026-12-02  
Status: Draft for stakeholder review; proposed behavior is not approved.  
Evidence: working tree inspected on 2026-12-02, based on commit `9357360b5795e5f8b443e4261db76593e38873bb` plus extensive uncommitted changes. Paths below refer to that working tree, not necessarily the commit. No runtime behavior was verified for this analysis.

## Problem and goal

Enhance the repository as a complete, understandable example of hexagonal architecture for an e-commerce modular monolith. In particular, explain and demonstrate which reusable business contracts or services belong in `internal/core`, how modules use them, and how adapters connect them. Completeness means covering the agreed example and its observable boundaries; it does not imply a production-ready store.

**Confirmed request:** improve the hexagonal example, especially `internal/core`, and consider reusable core services or core modules. **Current evidence:** `internal/core/commerce/commerce.go` contains shared errors, permissions, actor authorization, transaction and audit contracts, and `ListAudit`. Module-specific domain, ports, services and adapters live under `internal/modules`; `internal/adapters/app/registration.go` wires them. The working tree contains in-progress changes that must be preserved.

## Scope and exclusions

Proposed scope: shared core boundaries, reusable behavior justified by actual consumers, module integration, dependency rules, representative workflows, examples and verification. Existing accounts, catalog, cart, order, marketing and reviews are the initial inventory to assess. Proposed exclusions: live payments, multi-tenant or multi-seller operation, new business features, database migration and production readiness unless separately agreed. The demo payment and local email mechanisms remain examples unless the owner decides otherwise.

## Actors and permissions

- Learner/developer traces a use case and adds an adapter or module without needing framework knowledge inside business code.
- Customer, seller and admin exercise the application. Existing README describes ownership, seller catalog/fulfillment rights and admin roles, coupons and moderation; these are current documented behavior, not newly approved policy.
- Maintainer decides shared contracts and compatibility. The stakeholder decides the desired business scope and permission policy; no named owner is assumed.

## Functional and architecture requirements

Each item is proposed until accepted. Examples are candidates, not a mandate to centralize them.

| ID | Requirement and observable acceptance |
| --- | --- |
| CORE-01 | Define the purpose and admission rules for `internal/core`: shared concepts with stable semantics and demonstrated consumers may live there; module-specific rules stay with their owning module. **Accept:** each core package documents responsibility, consumers, dependencies and why it is shared. |
| CORE-02 | Assess existing actor/permission, error, transaction and audit contracts separately; retain, relocate or redesign each only with an explicit rationale. **Accept:** a mapping identifies owner, consumers and compatibility impact; a broad miscellaneous core is not the default. |
| CORE-03 | Provide a reusable core service only when it implements a shared business use case or policy with clear inputs, outputs and ownership. **Accept:** at least one representative example, if justified by the assessment, runs against fake ports without Fiber, GORM or PostgreSQL. A contract alone need not become a service. |
| CORE-04 | Keep module domain and application logic independent of HTTP, ORM and database implementations. **Accept:** an automated dependency-boundary check fails on forbidden imports, with explicit treatment of approved shared contracts. |
| CORE-05 | Define inbound and outbound ports at the boundary where they are consumed; adapters translate external requests, storage and integrations. **Accept:** a documented trace names the caller, use case, ports, adapters and composition root for a real flow, and adapter failures reach the caller as defined outcomes. |
| CORE-06 | Make module integration explicit without exposing another module's persistence models. **Accept:** the checkout trace shows cart, catalog, marketing and order public contracts, ownership and transaction participation; no module directly manipulates another module's tables as a new dependency. |
| CORE-07 | Document transaction ownership and failure semantics for shared workflows. **Accept:** checkout either commits its agreed changes together or rolls them back on a participating failure; concurrent stock and duplicate checkout scenarios have observable expected outcomes and tests. External side effects are not claimed to be rolled back by a database transaction. |
| CORE-08 | Provide an example of replacing an outbound adapter. **Accept:** the same use case can run with a fake implementation in tests and the configured implementation in the application without changing domain rules. |
| CORE-09 | Preserve the agreed existing API and persisted data when making boundary changes, or document and obtain approval for each breaking change. **Accept:** contract and migration checks cover the selected compatibility boundary and report failures. |
| CORE-10 | Document the complete path for adding a small capability: domain rule, use case, ports, adapters, composition and tests. **Accept:** the instructions refer to real files and a reader can identify where each responsibility belongs. |
| CORE-11 | Inventory implemented endpoints and workflows against agreed scope. **Accept:** each has an owner, entry point, use case, dependencies and test evidence, or is explicitly marked missing or excluded. Avoid assuming a listed endpoint is verified. |

## Business rules and edge cases

The README describes server-priced checkout, stock reservation, pending-order cancellation, a simulated payment and delivered-purchase reviews. Confirm these policies before treating them as acceptance requirements. For each approved flow specify valid states and transitions, required data, ownership, authorization denial, repeated requests, concurrent updates, and failures. Decide whether duplicate requests return the original result or a conflict, and how stock and coupon limits behave under concurrency. Do not assume the demo gateway guarantees real payment idempotency or reconciliation.

## Quality and verification requirements

- **Security:** define authorization for each actor and deny cross-owner access. Do not expose secrets in examples or logs. Demonstrate denied and unauthenticated paths.
- **Reliability:** test rollback at each transaction boundary and document outbox delivery's possible duplicate behavior. Establish recovery requirements for external systems before adding a real integration.
- **Maintainability:** enforce allowed imports and show contract ownership, composition and a fake-backed test; avoid moving a domain rule to core solely to reduce duplication.
- **Evidence:** run focused unit and adapter tests, boundary checks, `go test ./...` and `go build ./...`. Run PostgreSQL integration tests against a disposable database where available; report skipped checks. Unit tests alone cannot prove database locking or rollback.
- **Operational targets:** latency, availability, data retention and production security targets are undecided; do not invent values.

## Decisions needed

1. Is the goal a learning reference using the existing six modules, or a production-intended service? This determines the acceptance and operational scope and blocks a final completeness claim.
2. Which reusable core capability should be the worked example: authorization, audit, transaction coordination, or another specific cross-module business service? The assessment can proceed before this choice; implementation planning depends on it.
3. Which existing HTTP/API and database contracts must remain compatible? This blocks approval of breaking changes or migrations.
4. For checkout, payment and fulfillment, what are the required duplicate-request, concurrency and failure outcomes? These decisions affect money and state transitions and block final acceptance for those flows.
5. Are live payment, real email delivery and additional store features excluded? This determines the meaning of complete.

## Completion and handoff

Requirements are ready for implementation planning after the scope, ownership, compatibility and material business rules above are resolved. A plan should trace each accepted ID to affected packages, tests, dependencies and migration decisions. This document itself authorizes no application changes.
