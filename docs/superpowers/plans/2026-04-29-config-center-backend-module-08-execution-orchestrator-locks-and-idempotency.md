# Config Center Backend Module 08 Execution Orchestrator Locks And Idempotency Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Add request execution orchestration with scope-lock checks, idempotent request creation, revision conflict handling, adapter invocation, and `finalize_failed` semantics.

**Status:** Completed and merged to `main`.

**Feature commit:** `4f99985 feat: implement request execution orchestrator`

**Merged commit:** `dd71c74 merge: config center backend module 08`

**Architecture:** Keep execution orchestration in `internal/logic/requests`, behind existing request/auth/policy helpers. Use repository checks to prevent concurrent executing requests in the same service/environment scope. Extend the adapter contract with fake-backed validate/backup/apply operations for Module 08 only; real native adapters remain Module 11.

**Tech Stack:** Go 1.24, go-zero 1.9.x, goctl 1.10.1, PostgreSQL/sqlc request repositories, pgx/v5, in-memory adapter test doubles, Go `testing`.

---

## Source Documents

- `docs/superpowers/plans/2026-04-29-config-center-backend-module-roadmap.md`
- `docs/superpowers/plans/2026-04-29-config-center-backend-module-07-request-and-built-in-approval-workflow.md`
- `docs/tech-design.md`
- `apps/api/api/configcenter.api`

## Current Baseline

- Module 07 is merged to local `main` at merge commit `72034a2`.
- `POST /requests` creates draft requests and stores optional idempotency keys, but repeated idempotency requests do not yet return the existing request.
- Request state machine supports `approved -> executing -> completed/conflicted/failed/finalize_failed`.
- Adapter contract only supports `Read`.
- Requests repository can create/get/update requests and create steps/decisions, but it cannot yet query executing requests by scope.

## Non-Goals

- Do not implement real Helm, Cloud Run, Secret Manager, Kubernetes, or NFS adapters.
- Do not implement source version chain or durable snapshots beyond adapter backup metadata; Module 10 owns source version/snapshot foundation.
- Do not implement secret view execution; Module 09 owns secret-view protocol.
- Do not change frontend prototype/screenshot files.
- Do not push.

## File Structure

- Modify `apps/api/api/configcenter.api`: add `ExecuteRequest` route.
- Regenerate `apps/api/internal/types/types.go`, `apps/api/internal/handler/routes.go`, and generated execute handler/logic stubs.
- Modify `apps/api/queries/requests.sql`: add `CountExecutingRequestsByScope`.
- Regenerate sqlc files under `apps/api/internal/repository/db`.
- Modify `apps/api/internal/repository/interfaces.go`: add request repository count method.
- Modify `apps/api/internal/adapter/contract.go` and `memory.go`: add validate/backup/apply support.
- Modify request logic:
  - idempotency reuse in `createrequestlogic.go`
  - execution orchestration in `executerequestlogic.go`
  - execution helpers in `execution.go`
- Modify handlers under `apps/api/internal/handler/requests` for stable error handling.
- Add tests in `apps/api/internal/logic/requests/requestslogic_test.go` and `apps/api/internal/adapter/memory_test.go`.

## API Contract Target

Add:

```go
@handler ExecuteRequest
post /requests/:requestId/execute (RequestPath) returns (RequestResponse)
```

## Execution Semantics

- `CreateRequest` with a non-empty idempotency key first calls `GetRequestByIdempotencyKey`; if found, returns the existing request without creating a duplicate.
- `ExecuteRequest` requires an authenticated SRE/admin or direct-apply-capable actor within scope.
- `ExecuteRequest` only accepts `approved` requests.
- Before entering `executing`, query count of executing requests for the same `service_id + environment_id`; if count is non-zero, return `409 scope_locked`.
- Transition `approved -> executing` and set `executed_at`.
- Read current native revision through the adapter.
- If `expected_native_revision` is set and does not equal the adapter read revision, transition `executing -> conflicted` and return the conflicted request.
- Validate and apply through the fake adapter.
- If adapter apply fails, transition `executing -> failed`.
- If adapter apply succeeds but metadata finalization step/audit fails, transition `executing -> finalize_failed`.
- On success, transition `executing -> completed` and set `completed_at`.

## Error Semantics

- Scope lock conflict: `409 {"error":{"code":"scope_locked","message":"scope is locked"}}`.
- Invalid transition: `409 invalid_state_transition`.
- Adapter unavailable/failure: failed request response for apply failures; `503 source_unavailable` only when no connector exists before mutation.

## Implementation Tasks

### Task 1: Contract, SQL, And Adapter Expansion

- [x] Add `ExecuteRequest` route and run `goctl api go`.
- [x] Add `CountExecutingRequestsByScope` SQL and regenerate sqlc.
- [x] Extend `RequestRepository` with `CountExecutingRequestsByScope`.
- [x] Extend adapter `Connector` with `Validate`, `Backup`, and `Apply`.
- [x] Extend `MemoryConnector` with configured validate/apply errors and backup/apply return values.
- [x] Verify `go test ./internal/adapter ./internal/repository/db`.

### Task 2: Idempotent Request Creation

- [x] Add failing logic test proving repeated create with the same idempotency key returns an existing request and does not create another row.
- [x] Implement idempotency lookup before `CreateRequest`.
- [x] Verify `go test ./internal/logic/requests -run TestCreateRequestReturnsExistingIdempotentRequest -count=1`.

### Task 3: Execution Orchestrator

- [x] Add failing tests for scope lock, revision conflict, apply failure, finalize failure, and successful completion.
- [x] Implement execute logic using requeststate transitions and adapter calls.
- [x] Add stable handler error mapping for `scope_locked` and source unavailable.
- [x] Verify `go test ./internal/logic/requests ./internal/handler/requests -count=1`.

### Task 4: Full Verification And Merge

- [x] Run `cd apps/api && go test ./...`.
- [x] Run `npm test`.
- [x] Commit Module 08 on `codex/config-center-backend-module-08`.
- [x] Merge locally to `main`.
- [x] Update Module 08 plan and roadmap status after merge.

## Self-Review

- Module 08 exit criteria map to idempotency tests, executing scope count tests, revision conflict tests, finalize failure tests, and fake-adapter execution tests.
- Real source adapters and source version foundation remain explicitly out of scope for Module 08.
