# Config Center Backend Modular Development Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Split Config Center backend development into independently reviewable Go + go-zero modules that can be implemented one at a time.

**Architecture:** The backend lives under `apps/api` in the existing repository. go-zero generated handlers and logic stay thin; durable business rules live in `internal/domain`, persistence in `internal/repository`, and source-native behavior behind `internal/adapter`.

**Tech Stack:** Go, go-zero, PostgreSQL, goose, sqlc, pgx, Google OIDC, Go `testing`, React frontend planned under `apps/web`.

---

## Source Documents

Read these before implementing any module:

- `docs/superpowers/specs/2026-04-29-config-center-backend-implementation-spec-design.md`
- `docs/superpowers/specs/2026-04-29-config-center-stack-and-structure-decision.md`
- `docs/tech-design.md`
- `docs/ui-design.md`

## Module Sequence

### Module 01: Service Scaffold And API Contract

**Status:** Completed and merged to `main`.

**Plan file:** `docs/superpowers/plans/2026-04-29-config-center-backend-module-01-scaffold-and-contract.md`

**Purpose:** Create `apps/api`, initialize Go module, add the first go-zero `.api` contract, generate handlers/types/logic, and add a minimal runtime config.

**Exit criteria:**

- `apps/api` exists.
- `go test ./...` passes inside `apps/api`.
- The API contract includes auth/session, registry list, policy evaluate, request, and secret-view consume routes.
- No database or Google OIDC implementation is required in this module.

### Module 02: Database Schema And Repository Foundation

**Status:** Completed and merged to `main`.

**Plan file:** `docs/superpowers/plans/2026-04-29-config-center-backend-module-02-database-schema-and-repository-foundation.md`

**Purpose:** Add goose migrations, sqlc configuration, core SQL queries, generated DB package, and repository boundaries.

**Exit criteria:**

- Migrations define `users`, `sessions`, `services`, `environments`, `sources`, `fragments`, `requests`, `request_decisions`, `request_steps`, `source_versions`, `snapshots`, `restore_jobs`, `secret_views`, and `audit_events`.
- `sqlc generate` succeeds.
- Repository package exposes interfaces for auth/session, registry, request, secret view, and audit persistence.
- Database tests use a local PostgreSQL test database or transaction-bound integration test harness.

### Module 03: Domain State Machines And Policy

**Status:** Completed and merged to `main`.

**Plan file:** `docs/superpowers/plans/2026-04-29-config-center-backend-module-03-domain-state-machines-and-policy.md`

**Purpose:** Implement pure Go domain packages for request lifecycle, secret-view lifecycle, session email rules, role/scope policy, and approval decisions.

**Exit criteria:**

- Request transitions reject invalid transitions such as `completed -> draft`.
- `finalize_failed` is not treated as a normal terminal success/failure state.
- Secret views are single-use and cannot be consumed twice.
- `@clare.ai` email validation is covered.
- Built-in approval policy matches UI rules for non-QA dev, QA dev, stage/prod, secret view, and restore.

### Module 04: Auth And Session Runtime

**Status:** Completed and merged to `main`.

**Plan file:** `docs/superpowers/plans/2026-04-29-config-center-backend-module-04-auth-and-session-runtime.md`

**Purpose:** Implement Google OIDC start/callback, local user bootstrap, PostgreSQL-backed sessions, secure cookies, CSRF token issuance, session lookup, and logout.

**Exit criteria:**

- Non-`@clare.ai` Google accounts are rejected.
- First login creates a local `dev` user without overwriting elevated local roles on later logins.
- Session cookie is opaque, `Secure`, `HttpOnly`, and `SameSite=Lax` or stricter.
- State-changing endpoints reject missing or invalid CSRF token.
- `GET /api/v1/auth/session` returns the current user and permission summary.

### Module 05: Users, Roles, And Policy APIs

**Status:** Completed and merged to `main`.

**Plan file:** `docs/superpowers/plans/2026-04-29-config-center-backend-module-05-users-roles-and-policy-apis.md`

**Purpose:** Implement Users & Roles read/update APIs and `POST /api/v1/policies/evaluate`.

**Exit criteria:**

- Users list exposes SSO metadata, role, status, last login, and permission summary.
- Role changes produce audit events.
- Suspended users cannot use an existing session.
- Policy evaluate returns `allowed`, `request_required`, `approve_only`, or `denied` with an approval rule and reason.

### Module 06: Registry And Managed Source Read APIs

**Status:** Completed and merged to `main`.

**Plan file:** `docs/superpowers/plans/2026-04-29-config-center-backend-module-06-registry-and-managed-source-read-apis.md`

**Purpose:** Implement service/environment/source/fragment registry reads and masked fragment response shapes using adapter test doubles.

**Exit criteria:**

- `GET /services` supports active service listing.
- Environment and source lookups enforce session authorization.
- Fragment read responses include `source`, `fragment`, `version`, and `actions`.
- Normal read APIs never return secret plaintext.
- Adapter contracts are used; handlers do not contain source-native logic.

### Module 07: Request And Built-In Approval Workflow

**Status:** Completed and merged to `main`.

**Plan file:** `docs/superpowers/plans/2026-04-29-config-center-backend-module-07-request-and-built-in-approval-workflow.md`

**Purpose:** Implement create/submit/approve/reject/cancel/retry request APIs and request decision persistence.

**Exit criteria:**

- `POST /requests` creates a redacted draft request.
- Submit moves to `pending_approval` or `approved` based on policy.
- Approve/reject validates approver role and prevents default self-approval.
- Invalid state transitions return `409 invalid_state_transition`.
- Request audit events are emitted.

### Module 08: Execution Orchestrator, Locks, And Idempotency

**Status:** Completed and merged to `main`.

**Plan file:** `docs/superpowers/plans/2026-04-29-config-center-backend-module-08-execution-orchestrator-locks-and-idempotency.md`

**Purpose:** Add scope locks, idempotency keys, execution steps, revision prechecks, adapter invocation, conflict handling, and `finalize_failed` semantics.

**Exit criteria:**

- Only one executing request can hold a `service + environment` lock.
- Repeated idempotent request creation returns the existing request.
- Revision mismatch moves request to `conflicted`.
- Post-write metadata failure moves request to `finalize_failed`.
- Execution logic is tested with fake adapters.

### Module 09: Secret View Protocol

**Status:** Completed and merged to `main`.

**Plan file:** `docs/superpowers/plans/2026-04-29-config-center-backend-module-09-secret-view-protocol.md`

**Purpose:** Implement `view_secret` request integration, `secret_views` rows, single-use token validation, consume endpoint, no-store response headers, and redacted audit events.

**Exit criteria:**

- Approved secret view can be consumed once.
- Consumed or expired secret view returns the correct error.
- Plaintext appears only in the consume response body.
- Consume response includes `Cache-Control: no-store` and `Pragma: no-cache`.
- Logs, audit events, and database rows do not store plaintext.

### Module 10: Version, Snapshot, And Restore Foundation

**Status:** Completed and merged to `main`.

**Plan file:** `docs/superpowers/plans/2026-04-29-config-center-backend-module-10-version-snapshot-and-restore-foundation.md`

**Purpose:** Implement source version chain, snapshot metadata, restore preview, and restore request creation without real native restore adapters.

**Exit criteria:**

- `source_versions.version_no` is monotonic within a source.
- Restore preview returns redacted impact metadata.
- Restore execution creates a new current version rather than mutating historical rows.
- Snapshot rows store only encrypted object references and metadata.

### Module 11: Source Adapters

**Status:** Completed and merged to `main`.

**Plan file:** `docs/superpowers/plans/2026-04-29-config-center-backend-module-11-source-adapters.md`

**Purpose:** Implement real adapters one source type at a time.

**Adapter order:**

1. Helm values
2. Cloud Run `envs`
3. Cloud Run `envs_secret` binding
4. Secret Manager secret value
5. Kubernetes Secret
6. NFS file

**Exit criteria:**

- Each adapter has read, validate, diff, backup, apply, restore, and secret resolution tests where applicable.
- Each adapter enforces expected native revision conflict detection.
- Each adapter preserves masking rules and never leaks plaintext through normal read responses.

### Module 12: Observability, Hardening, And Release Readiness

**Status:** Completed and merged to `main`.

**Plan file:** `docs/superpowers/plans/2026-04-29-config-center-backend-module-12-observability-hardening-and-release-readiness.md`

**Purpose:** Add structured audit coverage, metrics, operational health checks, request logging redaction checks, and CI commands.

**Exit criteria:**

- Auth, request, secret view, source version, and restore audit events are covered.
- Sensitive values are redacted from logs and metrics.
- Health endpoints cover process and database readiness.
- CI runs Node doc/prototype tests and Go backend tests.

## Development Rules

- Implement modules in order.
- Finish one module with tests and commit before starting the next module.
- Do not add production React code until backend module boundaries are stable.
- Do not move `docs/prototypes/config-center-ui`; it remains the UI design prototype.
- Do not add machine-to-machine auth in v1.
- Do not add drift or reconcile APIs in v1.
- Keep generated go-zero transport code thin.
- Keep business rules in domain packages and persistence in repository packages.

## Completed Modules

- Module 01: Service Scaffold And API Contract
- Module 02: Database Schema And Repository Foundation
- Module 03: Domain State Machines And Policy
- Module 04: Auth And Session Runtime
- Module 05: Users, Roles, And Policy APIs
- Module 06: Registry And Managed Source Read APIs
- Module 07: Request And Built-In Approval Workflow
- Module 08: Execution Orchestrator, Locks, And Idempotency
- Module 09: Secret View Protocol
- Module 10: Version, Snapshot, And Restore Foundation
- Module 11: Source Adapters
- Module 12: Observability, Hardening, And Release Readiness

## Current Next Step

Backend module sequence is complete.

- Run final release review when ready.
- Push `main` after confirming the existing user-owned PRD/UI/prototype/screenshot/OpenSpec working-tree changes should remain local or be committed separately.
