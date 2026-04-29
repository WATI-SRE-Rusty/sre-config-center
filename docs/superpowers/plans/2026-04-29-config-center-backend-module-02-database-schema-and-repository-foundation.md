# Config Center Backend Module 02 Database Schema And Repository Foundation Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Add the PostgreSQL schema, sqlc query generation, repository interfaces, repository constructors, and foundational database tests for Config Center backend persistence.

**Architecture:** The module keeps go-zero transport code thin and introduces persistence under `apps/api/internal/repository`. SQL ownership is split between goose migrations, sqlc query files, generated `internal/repository/db` code, and hand-written repository boundary interfaces. Request lifecycle validation, approval policy, source adapters, and workflow orchestration remain out of scope for later modules.

**Tech Stack:** Go 1.24.0, go-zero 1.10.1, PostgreSQL, goose, sqlc, pgx/v5, Go `testing`.

---

## Source Context

Read before implementation:

- `docs/superpowers/specs/2026-04-29-config-center-backend-implementation-spec-design.md`
- `docs/superpowers/plans/2026-04-29-config-center-backend-module-roadmap.md`
- `docs/tech-design.md`
- `docs/prd.md`
- `apps/api/api/configcenter.api`

## Scope

In scope:

- Add goose migration files for the Module 02 persistence tables.
- Add `sqlc.yaml` and SQL query files.
- Generate typed query code into `apps/api/internal/repository/db`.
- Add repository interfaces and a PostgreSQL-backed repository root.
- Add configuration fields for database connection settings without requiring a database for current stub handlers.
- Add schema and repository tests, including optional PostgreSQL integration tests gated by `CONFIG_CENTER_TEST_DATABASE_DSN`.

Out of scope:

- Business state-machine validation.
- Built-in approval policy implementation.
- Google OIDC runtime implementation.
- Request execution/orchestration.
- Source adapter implementation.
- Plaintext secret storage.
- Production frontend work.

## Files

Create:

```text
apps/api/migrations/000001_create_config_center_core.sql
apps/api/queries/audit_events.sql
apps/api/queries/registry.sql
apps/api/queries/requests.sql
apps/api/queries/secret_views.sql
apps/api/queries/sessions.sql
apps/api/queries/source_versions.sql
apps/api/sqlc.yaml
apps/api/internal/repository/interfaces.go
apps/api/internal/repository/postgres.go
apps/api/internal/repository/db/*.go
apps/api/internal/repository/migrations_test.go
apps/api/internal/repository/postgres_test.go
```

Modify:

```text
apps/api/go.mod
apps/api/go.sum
apps/api/internal/config/config.go
apps/api/internal/svc/servicecontext.go
```

## Task 1: Prepare Tooling And Baseline

**Files:**

- No source changes

- [ ] **Step 1: Verify clean isolated worktree**

Run:

```bash
git status --short --branch
```

Expected: branch is `codex/config-center-backend-module-02` and no tracked or untracked implementation files are present except this plan if it has not been committed yet.

- [ ] **Step 2: Verify baseline tests**

Run:

```bash
npm run test:api
cd apps/api && goctl api validate --api api/configcenter.api && go test ./...
```

Expected: all commands pass.

- [ ] **Step 3: Install sqlc if missing**

Run:

```bash
cd apps/api
sqlc version || GOTOOLCHAIN=go1.24.0 go install github.com/sqlc-dev/sqlc/cmd/sqlc@v1.29.0
sqlc version
```

Expected: `sqlc` prints a version.

## Task 2: Add PostgreSQL Migration

**Files:**

- Create: `apps/api/migrations/000001_create_config_center_core.sql`
- Test: `apps/api/internal/repository/migrations_test.go`

- [ ] **Step 1: Write migration structure test first**

Create `apps/api/internal/repository/migrations_test.go` with tests that read `migrations/000001_create_config_center_core.sql` and assert it contains `-- +goose Up`, `-- +goose Down`, all required table names, and no column intended for plaintext secret values.

- [ ] **Step 2: Run migration structure test and verify it fails**

Run:

```bash
cd apps/api
go test ./internal/repository -run TestInitialMigrationContainsRequiredTables -count=1
```

Expected: fail because the migration does not exist yet.

- [ ] **Step 3: Create the initial goose migration**

Create `apps/api/migrations/000001_create_config_center_core.sql` defining:

- `users`
- `sessions`
- `role_assignments`
- `services`
- `environments`
- `sources`
- `fragments`
- `requests`
- `request_decisions`
- `request_steps`
- `source_versions`
- `snapshots`
- `restore_jobs`
- `secret_views`
- `audit_events`

Use PostgreSQL-native constraints:

- `jsonb` for redacted metadata, native refs, selectors, sensitivity policies, request payloads, diffs, and secret refs.
- `timestamptz` for time fields.
- `CHECK` constraints for role, status, request type, request status, decision, source type, fragment type, step status, secret-view status, and environment stage.
- Unique `users.email`.
- Unique `sessions.session_hash`.
- Unique `services.name`.
- Unique `(service_id, name)` on `environments`.
- Unique `(source_id, fragment_key)` on `fragments`.
- Unique `(source_id, version_no)` on `source_versions`.
- Unique request idempotency key for non-null `idempotency_key`.
- Foreign keys matching the spec.
- `sources.current_version_id` as a nullable foreign key added after `source_versions` exists.
- Down migration drops tables in dependency order.

- [ ] **Step 4: Run migration structure test and verify it passes**

Run:

```bash
cd apps/api
go test ./internal/repository -run TestInitialMigrationContainsRequiredTables -count=1
```

Expected: pass.

## Task 3: Add sqlc Configuration And Queries

**Files:**

- Create: `apps/api/sqlc.yaml`
- Create: `apps/api/queries/*.sql`
- Create generated: `apps/api/internal/repository/db/*.go`
- Modify: `apps/api/go.mod`
- Modify: `apps/api/go.sum`

- [ ] **Step 1: Add sqlc config**

Create `apps/api/sqlc.yaml` with PostgreSQL engine, schema path `migrations`, query path `queries`, and Go output package `db` under `internal/repository/db` using `pgx/v5`.

- [ ] **Step 2: Add auth/session queries**

Create `apps/api/queries/sessions.sql` with named queries for creating/upserting users, getting a user by email, creating sessions, finding active sessions with the joined user record, touching last seen time, and revoking sessions.

- [ ] **Step 3: Add registry queries**

Create `apps/api/queries/registry.sql` with named queries for listing active services, getting service by name, listing environments by service, listing sources by service/environment, and listing fragments by source.

- [ ] **Step 4: Add request queries**

Create `apps/api/queries/requests.sql` with named queries for creating a request, getting a request, listing recent requests, updating request status timestamps, inserting decisions, and inserting request steps. These queries persist redacted payload/diff data only.

- [ ] **Step 5: Add secret-view, source-version, and audit queries**

Create:

- `apps/api/queries/secret_views.sql`
- `apps/api/queries/source_versions.sql`
- `apps/api/queries/audit_events.sql`

Include create/get/update operations needed by later modules without fetching or persisting plaintext.

- [ ] **Step 6: Add pgx dependency**

Run:

```bash
cd apps/api
GOTOOLCHAIN=go1.24.0 go get github.com/jackc/pgx/v5@v5.7.2
```

Expected: `go.mod` and `go.sum` include pgx dependencies.

- [ ] **Step 7: Generate sqlc code**

Run:

```bash
cd apps/api
sqlc generate
```

Expected: generated Go files appear under `apps/api/internal/repository/db`.

- [ ] **Step 8: Verify generated package compiles**

Run:

```bash
cd apps/api
go test ./internal/repository/db
```

Expected: pass.

## Task 4: Add Repository Interfaces And PostgreSQL Root

**Files:**

- Create: `apps/api/internal/repository/interfaces.go`
- Create: `apps/api/internal/repository/postgres.go`
- Test: `apps/api/internal/repository/postgres_test.go`

- [ ] **Step 1: Write repository compile tests first**

Create `apps/api/internal/repository/postgres_test.go` with compile-time assertions that `*repository.PostgresRepositories` exposes `AuthSessions`, `Registry`, `Requests`, `SecretViews`, and `Audit` repositories.

- [ ] **Step 2: Run repository compile test and verify it fails**

Run:

```bash
cd apps/api
go test ./internal/repository -run TestPostgresRepositoriesExposeBoundaries -count=1
```

Expected: fail because repository interfaces and implementation do not exist yet.

- [ ] **Step 3: Create repository interfaces**

Create `apps/api/internal/repository/interfaces.go` defining these boundaries:

- `AuthSessionRepository`
- `RegistryRepository`
- `RequestRepository`
- `SecretViewRepository`
- `AuditRepository`
- `Repositories`

Keep method signatures narrow and use `context.Context`, sqlc generated model/param types, and `pgtype`/`pgx` compatible values where generated code requires them.

- [ ] **Step 4: Create PostgreSQL repository root**

Create `apps/api/internal/repository/postgres.go` with:

- `type PostgresRepositories struct`
- `func NewPostgresRepositories(pool *pgxpool.Pool) *PostgresRepositories`
- `func NewPostgresRepositoriesWithQuerier(q db.DBTX) *PostgresRepositories`
- Boundary getter methods that satisfy `Repositories`
- Small repository structs that delegate to sqlc generated queries

Do not add state-machine validation or approval logic.

- [ ] **Step 5: Run repository compile tests**

Run:

```bash
cd apps/api
go test ./internal/repository -count=1
```

Expected: pass. If `CONFIG_CENTER_TEST_DATABASE_DSN` is unset, integration tests should skip with a clear message.

## Task 5: Wire Optional Database Config Into go-zero Context

**Files:**

- Modify: `apps/api/internal/config/config.go`
- Modify: `apps/api/internal/svc/servicecontext.go`
- Modify: `apps/api/etc/configcenter.yaml`

- [ ] **Step 1: Add database config**

Modify `apps/api/internal/config/config.go` to add:

```go
type DatabaseConf struct {
    DSN string `json:",optional"`
}
```

and include `Database DatabaseConf `json:",optional"` in `Config`.

- [ ] **Step 2: Add repository field to service context**

Modify `apps/api/internal/svc/servicecontext.go` so `ServiceContext` contains `Repositories repository.Repositories`. If `Database.DSN` is empty, leave repositories nil so current generated handlers keep running without a local database. If non-empty, open a `pgxpool.Pool` and initialize `repository.NewPostgresRepositories(pool)`.

- [ ] **Step 3: Add empty database config to YAML**

Modify `apps/api/etc/configcenter.yaml` with a `Database` block containing an empty `DSN` placeholder.

- [ ] **Step 4: Run API compile tests**

Run:

```bash
cd apps/api
go test ./...
```

Expected: pass.

## Task 6: Optional PostgreSQL Migration Integration Test

**Files:**

- Modify: `apps/api/internal/repository/migrations_test.go`

- [ ] **Step 1: Add gated integration test**

Add `TestInitialMigrationAppliesToPostgres` that:

- Reads `CONFIG_CENTER_TEST_DATABASE_DSN`.
- Skips if the env var is empty.
- Connects through `pgxpool`.
- Runs the goose migration against the test database.
- Verifies the required tables exist in `information_schema.tables`.
- Rolls the migration down.

- [ ] **Step 2: Run without database**

Run:

```bash
cd apps/api
go test ./internal/repository -run TestInitialMigrationAppliesToPostgres -count=1
```

Expected: skipped when `CONFIG_CENTER_TEST_DATABASE_DSN` is unset.

- [ ] **Step 3: Run with database when available**

Run only if a disposable PostgreSQL database is available:

```bash
cd apps/api
CONFIG_CENTER_TEST_DATABASE_DSN='postgres://postgres:postgres@localhost:5432/config_center_test?sslmode=disable' go test ./internal/repository -run TestInitialMigrationAppliesToPostgres -count=1
```

Expected: pass. Do not require this for local completion if no PostgreSQL service is available.

## Task 7: Final Verification

**Files:**

- All Module 02 files

- [ ] **Step 1: Format Go code**

Run:

```bash
cd apps/api
gofmt -w internal/config/config.go internal/svc/servicecontext.go internal/repository
```

Expected: no formatting diff remains.

- [ ] **Step 2: Validate API contract**

Run:

```bash
cd apps/api
goctl api validate --api api/configcenter.api
```

Expected: `api format ok`.

- [ ] **Step 3: Run backend tests**

Run:

```bash
npm run test:api
cd apps/api && go test ./...
```

Expected: pass.

- [ ] **Step 4: Generate code is stable**

Run:

```bash
cd apps/api
sqlc generate
git diff --exit-code -- internal/repository/db
```

Expected: no diff in generated sqlc code.

- [ ] **Step 5: Review staged scope before commit**

Run:

```bash
git status --short
```

Expected: only Module 02 plan, migration, sqlc, repository, config, and module dependency files are modified.

## Self-Review

Spec coverage:

- Required Module 02 tables are covered by Task 2.
- `sqlc generate` is covered by Task 3.
- Repository boundaries for auth/session, registry, request, secret view, and audit are covered by Task 4.
- Database tests are covered by Tasks 2, 4, and 6.
- State machines, approval policy, source adapters, secret consumption behavior, and orchestrator locking are intentionally deferred.

Placeholder scan:

- No task depends on an unspecified later implementation.
- Optional PostgreSQL integration is gated by `CONFIG_CENTER_TEST_DATABASE_DSN` and is not required when no disposable database exists.

Type consistency:

- SQL query generated types live under `internal/repository/db`.
- Hand-written repository methods delegate to sqlc generated methods and avoid custom domain types until Module 03.
