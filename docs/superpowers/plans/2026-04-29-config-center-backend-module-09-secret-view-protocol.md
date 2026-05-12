# Config Center Backend Module 09 Secret View Protocol Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Implement the approved secret-view protocol with one-time token validation, fake-adapter secret resolution, no-store consume responses, and redacted audit events.

**Status:** Completed and merged to `main`.

**Feature commit:** `5829567 feat: implement secret view protocol`

**Merged commit:** `21c2174 merge: config center backend module 09`

**Architecture:** Keep request approval integration in `internal/logic/requests` so approved `view_secret` requests create a `secret_views` grant and one-time token. Keep consume orchestration in `internal/logic/secretviews`; handlers parse input, map stable errors, and set no-store headers. Extend the adapter contract with fake-backed `ResolveSecret` only; real Secret Manager/Kubernetes/NFS adapters remain Module 11.

**Tech Stack:** Go 1.24, go-zero 1.9.x, goctl 1.10.1, PostgreSQL/sqlc repositories, pgx/v5, in-memory adapter test doubles, Go `testing`.

---

## Source Documents

- `docs/superpowers/plans/2026-04-29-config-center-backend-module-roadmap.md`
- `docs/superpowers/plans/2026-04-29-config-center-backend-module-08-execution-orchestrator-locks-and-idempotency.md`
- `docs/superpowers/plans/2026-04-29-config-center-backend-module-07-request-and-built-in-approval-workflow.md`
- `docs/tech-design.md`
- `apps/api/api/configcenter.api`

## Current Baseline

- Module 08 is merged to local `main` at merge commit `dd71c74`.
- `POST /api/v1/secret-views/:secretViewId/consume` exists as a scaffold with no logic.
- `secret_views` SQL already supports create, approved-token lookup, consume, and status update.
- Request approval paths do not yet create secret-view grants.
- Adapter test doubles can read/validate/backup/apply but cannot resolve secret plaintext.

## Non-Goals

- Do not implement real Helm, Cloud Run, Secret Manager, Kubernetes, or NFS adapters.
- Do not persist secret plaintext in database rows, audit events, logs, or request metadata.
- Do not implement source version or snapshot restore behavior.
- Do not change frontend prototype or screenshot files.
- Do not push.

## File Structure

- Modify `apps/api/api/configcenter.api`: add `SecretViewGrantInfo`, include optional `secret_view` on request responses, and add a JSON `token` body to consume requests.
- Regenerate go-zero types/routes/secret-view handler stubs with `goctl api go`.
- Modify `apps/api/internal/adapter/contract.go` and `memory.go`: add `ResolveSecret`.
- Modify `apps/api/internal/svc/servicecontext.go`: rename semantics remain `SourceReaders`; no new production adapter wiring.
- Modify request logic:
  - add secret-view token helpers in `secret_view_grants.go`
  - create grants when `view_secret` transitions to approved
  - return the one-time token only in the approval/direct-approval response
- Modify secret-view logic:
  - authenticate actor
  - hash supplied token
  - lookup approved, unexpired grant
  - ensure viewer matches current actor
  - resolve plaintext through fake adapter
  - mark consumed
  - write redacted audit metadata
- Modify secret-view handler:
  - stable error mapping
  - set `Cache-Control: no-store` and `Pragma: no-cache` on successful consume responses
- Add tests:
  - request logic creates a grant for approved `view_secret`
  - consume succeeds once and returns plaintext only in response
  - bad token, expired/consumed grant, wrong viewer, missing adapter, and adapter failure map correctly
  - handler emits no-store headers

## API Contract Target

```go
type SecretViewGrantInfo {
	Id        string `json:"id,optional"`
	Token     string `json:"token,optional"`
	ExpiresAt string `json:"expires_at,optional"`
}

type RequestResponse {
	Request    RequestInfo         `json:"request"`
	SecretView SecretViewGrantInfo `json:"secret_view,optional"`
}

type SecretViewConsumeRequest {
	SecretViewId string `path:"secretViewId"`
	Token        string `json:"token"`
}

@handler ConsumeSecretView
post /secret-views/:secretViewId/consume (SecretViewConsumeRequest) returns (SecretViewConsumeResponse)
```

## Security Semantics

- Secret-view grants are created only for requests with `type = "view_secret"` when the request becomes `approved`.
- The single-use token is generated once, hashed with `authruntime.HashToken`, and only the hash is stored in `secret_views.single_use_token_hash`.
- The raw token is returned only in the request approval/direct-approval response as `secret_view.token`.
- Consume requires the authenticated viewer to match `secret_views.viewer_id`.
- Consume requires an approved, unexpired grant and a matching token hash.
- Plaintext is resolved through `adapter.Registry.ResolveSecret` and appears only in `SecretViewConsumeResponse.Value`.
- Audit metadata contains `secret_view_id`, `request_id`, `source_id`, and `fragment_id`; it never contains plaintext or token.

## Task 1: API And Adapter Contract

- [x] Add `SecretViewGrantInfo` and `SecretViewConsumeRequest` to `apps/api/api/configcenter.api`.
- [x] Update `RequestResponse` to include optional `SecretView`.
- [x] Change consume route input from `SecretViewPath` to `SecretViewConsumeRequest`.
- [x] Run `cd apps/api && goctl api validate --api api/configcenter.api && goctl api go --api api/configcenter.api --dir .`.
- [x] Extend `adapter.Connector` and `adapter.Registry` with `ResolveSecret`.
- [x] Extend `MemoryConnector` with `Secrets map[string]string`, `ResolveSecretErr error`, and deterministic lookup by `source.ID + "/" + fragment.ID`.
- [x] Verify `cd apps/api && go test ./internal/adapter ./internal/types`.

## Task 2: Secret-View Grant Creation

- [x] Add request logic tests for approved `view_secret` requests creating exactly one secret-view grant.
- [x] Implement token generation and hashing helpers in `internal/logic/requests/secret_view_grants.go`.
- [x] Extend request repository access to include `SecretViews()`.
- [x] Create a grant when submit direct-approves a `view_secret` request.
- [x] Create a grant when an approver approves a pending `view_secret` request.
- [x] Return grant id/token/expires_at in the response that creates the grant.
- [x] Verify `cd apps/api && go test ./internal/logic/requests -run SecretView -count=1`.

## Task 3: Consume Logic And Handler

- [x] Add secret-view logic tests for success, consume-once, invalid token, wrong viewer, expired grant, missing adapter, and adapter error.
- [x] Implement `ConsumeSecretView(r *http.Request, req *types.SecretViewConsumeRequest)`.
- [x] Parse `secret_ref` JSON into a redacted map for adapter resolution.
- [x] Call `MarkSecretViewConsumed` only after successful adapter resolution.
- [x] Write redacted `secret_view.consumed` audit events.
- [x] Add stable handler error mapping for `invalid_request`, `unauthenticated`, `permission_denied`, `not_found`, `secret_view_expired`, `secret_view_consumed`, `source_unavailable`, and `service_unavailable`.
- [x] Set `Cache-Control: no-store` and `Pragma: no-cache` before writing successful JSON responses.
- [x] Verify `cd apps/api && go test ./internal/logic/secretviews ./internal/handler/secretviews -count=1`.

## Task 4: Full Verification And Merge

- [x] Run `cd apps/api && go test ./...`.
- [x] Run `npm test`.
- [x] Commit Module 09 on `codex/config-center-backend-module-09`.
- [x] Merge locally to `main`.
- [x] Update Module 09 plan and roadmap status after merge.

## Self-Review

- The plan covers token hashing, one-time consume, no-store headers, fake adapter secret resolution, redacted audit, and no plaintext persistence.
- Real native source adapters remain Module 11.
- Source version/snapshot/restore behavior remains Module 10.
