# Config Center Backend Module 10 Version Snapshot And Restore Foundation Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Add source version creation, snapshot metadata, restore preview, and restore request creation without real native restore adapters.

**Status:** Completed and merged to `main`.

**Feature commit:** `d32231e feat: implement version snapshot restore foundation`

**Merged commit:** `4bbf978 merge: config center backend module 10`

**Architecture:** Keep source version and restore orchestration in focused backend logic packages while preserving thin go-zero handlers. Request execution will persist snapshot metadata and a new monotonic source version after fake-adapter apply succeeds. Restore preview/request APIs will use existing version rows and redacted metadata only; real native restore adapter behavior remains Module 11.

**Tech Stack:** Go 1.24, go-zero 1.9.x, goctl 1.10.1, PostgreSQL/sqlc repositories, pgx/v5, fake adapters, Go `testing`.

---

## Source Documents

- `docs/superpowers/plans/2026-04-29-config-center-backend-module-roadmap.md`
- `docs/superpowers/plans/2026-04-29-config-center-backend-module-08-execution-orchestrator-locks-and-idempotency.md`
- `docs/superpowers/plans/2026-04-29-config-center-backend-module-09-secret-view-protocol.md`
- `docs/tech-design.md`
- `apps/api/api/configcenter.api`

## Current Baseline

- Module 09 is merged to local `main` at merge commit `21c2174`.
- `snapshots`, `source_versions`, and `restore_jobs` tables already exist.
- `CreateSnapshot`, `CreateSourceVersion`, `ListSourceVersions`, `GetSourceVersionByID`, and `SetSourceCurrentVersion` SQL already exist.
- Request execution currently calls adapter backup/apply but does not persist snapshot/source-version metadata.
- Restore APIs do not exist yet.

## Non-Goals

- Do not implement real Helm, Cloud Run, Secret Manager, Kubernetes, or NFS restore adapters.
- Do not mutate historical source version rows during restore.
- Do not store plaintext in snapshots, source versions, restore previews, request payloads, or audit events.
- Do not change frontend prototype or screenshot files.
- Do not push.

## File Structure

- Modify `apps/api/api/configcenter.api`: add source version list, restore preview, and restore request routes.
- Regenerate go-zero types/routes and add generated-style handlers/logic under `internal/handler/versions`, `internal/logic/versions`, `internal/handler/restore`, and `internal/logic/restore`.
- Modify `apps/api/queries/source_versions.sql`: add `GetLatestSourceVersionForSource`.
- Add `apps/api/queries/restore_jobs.sql`: create/list/update restore job primitives.
- Regenerate sqlc files under `internal/repository/db`.
- Extend `repository.VersionRepository` with latest-version lookup.
- Add `repository.RestoreRepository` and wire it through `repository.Repositories`.
- Modify request execution to create snapshot metadata and source version on successful apply.
- Add focused tests for version monotonicity, source current version update, restore preview redaction, and restore request creation.

## API Contract Target

```go
type SourceVersionsPath {
	SourceId string `path:"sourceId"`
}

type SourceVersionInfo {
	Id             string `json:"id"`
	SourceId       string `json:"source_id"`
	VersionNo      int64  `json:"version_no"`
	NativeRevision string `json:"native_revision"`
	SnapshotId     string `json:"snapshot_id,optional"`
	CreatedAt      string `json:"created_at"`
}

type SourceVersionListResponse {
	Versions []SourceVersionInfo `json:"versions"`
}

type RestorePreviewRequest {
	SourceId      string `json:"source_id"`
	FromVersionId string `json:"from_version_id"`
	TargetVersionId string `json:"target_version_id"`
}

type RestorePreviewResponse {
	SourceId string `json:"source_id"`
	FromVersion SourceVersionInfo `json:"from_version"`
	TargetVersion SourceVersionInfo `json:"target_version"`
	Impact string `json:"impact"`
	RedactedSummary string `json:"redacted_summary"`
}

type RestoreRequestBody {
	Type string `json:"type"`
	Service string `json:"service"`
	Environment string `json:"environment"`
	SourceId string `json:"source_id"`
	FromVersionId string `json:"from_version_id"`
	TargetVersionId string `json:"target_version_id"`
	Reason string `json:"reason"`
	IdempotencyKey string `json:"idempotency_key,optional"`
}
```

Routes:

```go
@handler ListSourceVersions
get /sources/:sourceId/versions (SourceVersionsPath) returns (SourceVersionListResponse)

@handler PreviewRestore
post /restore/preview (RestorePreviewRequest) returns (RestorePreviewResponse)

@handler CreateRestoreRequest
post /restore/requests (RestoreRequestBody) returns (RequestResponse)
```

## Task 1: SQL, Repository, And API Contract

- [x] Add latest-version and restore-job SQL queries.
- [x] Regenerate sqlc.
- [x] Extend repository interfaces and postgres wiring.
- [x] Add API contract types/routes and regenerate go-zero code.
- [x] Verify `cd apps/api && go test ./internal/repository ./internal/repository/db ./internal/types`.

## Task 2: Persist Versions During Execution

- [x] Add request execution tests proving successful apply creates a snapshot row, creates the next source version number, and updates `sources.current_version_id`.
- [x] Add tests proving metadata finalization failure still moves the request to `finalize_failed`.
- [x] Implement `finalizeSourceVersion` helper in request execution.
- [x] Store snapshot `storage_uri` from adapter backup ID, content hash as a metadata hash, and encryption key ref as `module10-fake-key`.
- [x] Verify `cd apps/api && go test ./internal/logic/requests -run ExecuteRequest -count=1`.

## Task 3: Version Read And Restore Preview APIs

- [x] Add version list logic with authentication and source visibility checks.
- [x] Add restore preview logic that loads both versions, confirms same source, and returns only redacted metadata.
- [x] Add stable error mapping for restore handlers.
- [x] Verify `cd apps/api && go test ./internal/logic/versions ./internal/logic/restore ./internal/handler/restore -count=1`.

## Task 4: Restore Request Creation

- [x] Add create-restore-request logic that validates policy action `restore`.
- [x] Store restore metadata in redacted request payload/diff JSON.
- [x] Create a `restore_jobs` row linked to the restore request.
- [x] Verify `cd apps/api && go test ./internal/logic/restore ./internal/logic/requests -count=1`.

## Task 5: Full Verification And Merge

- [x] Run `cd apps/api && go test ./...`.
- [x] Run `npm test`.
- [x] Commit Module 10 on `codex/config-center-backend-module-10`.
- [x] Merge locally to `main`.
- [x] Update Module 10 plan and roadmap status after merge.

## Self-Review

- The plan covers monotonic source versions, current-version updates, snapshot metadata, restore preview, and restore request creation.
- Real native restore application remains Module 11.
- No task stores secret plaintext or mutates historical source version rows.
