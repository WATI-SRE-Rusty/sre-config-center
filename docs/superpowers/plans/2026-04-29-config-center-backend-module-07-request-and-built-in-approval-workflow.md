# Config Center Backend Module 07 Request And Built-In Approval Workflow Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Status:** Completed and merged to `main`.

**Feature commit:** `dd0afb6 feat: implement request approval workflow`

**Merged commit:** `72034a2 merge: config center backend module 07`

**Goal:** Implement authenticated request creation, submission, approval, rejection, cancellation, and retry workflow APIs with built-in policy decisions and stable state-transition errors.

**Architecture:** Keep go-zero handlers as parsing/error-mapping shells and place request workflow orchestration in `internal/logic/requests`. Reuse Module 03 `requeststate` transitions and Module 05 policy/scoped-role behavior. Persistence stays behind existing repository interfaces and sqlc request queries; Module 07 records decisions, steps, and audit events but does not execute source writes.

**Tech Stack:** Go 1.24, go-zero 1.9.x, goctl 1.10.1, PostgreSQL/sqlc request repositories, pgx/v5, Go `testing`.

---

## Source Documents

- `docs/superpowers/plans/2026-04-29-config-center-backend-module-roadmap.md`
- `docs/superpowers/plans/2026-04-29-config-center-backend-module-06-registry-and-managed-source-read-apis.md`
- `docs/superpowers/plans/2026-04-29-config-center-backend-module-05-users-roles-and-policy-apis.md`
- `docs/superpowers/plans/2026-04-29-config-center-backend-module-03-domain-state-machines-and-policy.md`
- `docs/tech-design.md`
- `apps/api/api/configcenter.api`

## Current Baseline

- Module 06 is merged to local `main` at merge commit `d09069d`.
- Latest docs commit is `72c372f docs: update backend roadmap after module 06`.
- Request routes already exist for create, submit, approve, and reject.
- `apps/api/internal/domain/requeststate` already defines draft, pending approval, approved, rejected, cancelled, retry, and invalid transition behavior.
- `apps/api/queries/requests.sql` already creates requests, gets requests, updates status timestamps, creates decisions, and creates request steps.
- `apps/api/internal/logic/requests` files are still scaffolds.

## Non-Goals

- Do not implement execution orchestration, scope locks, idempotent execution, native revision prechecks, or adapter apply calls. Those start in Module 08.
- Do not implement real Helm, Cloud Run, Secret Manager, Kubernetes, or NFS adapters.
- Do not create secret-view records or consume flows. Those belong to Module 09.
- Do not change frontend prototype or screenshot files.
- Do not stage or revert existing PRD/UI/prototype/screenshot/OpenSpec working-tree changes.

## File Structure

- Modify `apps/api/api/configcenter.api`: add cancel/retry routes and request path/body fields needed by the workflow.
- Regenerate `apps/api/internal/types/types.go` and `apps/api/internal/handler/routes.go`.
- Create generated-style handlers:
  - `apps/api/internal/handler/requests/cancelrequesthandler.go`
  - `apps/api/internal/handler/requests/retryrequesthandler.go`
- Create request handler error mapping in `apps/api/internal/handler/requests/errors.go`.
- Modify generated request handlers to pass `*http.Request` into logic and use stable error mapping.
- Modify request logic files:
  - `apps/api/internal/logic/requests/createrequestlogic.go`
  - `apps/api/internal/logic/requests/submitrequestlogic.go`
  - `apps/api/internal/logic/requests/approverequestlogic.go`
  - `apps/api/internal/logic/requests/rejectrequestlogic.go`
  - `apps/api/internal/logic/requests/cancelrequestlogic.go`
  - `apps/api/internal/logic/requests/retryrequestlogic.go`
- Create request logic helpers:
  - `apps/api/internal/logic/requests/authz.go`
  - `apps/api/internal/logic/requests/mapping.go`
  - `apps/api/internal/logic/requests/workflow.go`
  - `apps/api/internal/logic/requests/ids.go`
- Add tests:
  - `apps/api/internal/logic/requests/requestslogic_test.go`
  - `apps/api/internal/handler/requests/requestshandler_test.go`

## API Contract Target

Extend request shapes:

```go
type CreateRequestBody {
	Type                   string `json:"type"`
	Service                string `json:"service"`
	Environment            string `json:"environment"`
	SourceId               string `json:"source_id"`
	FragmentId             string `json:"fragment_id,optional"`
	ExpectedNativeRevision string `json:"expected_native_revision,optional"`
	Reason                 string `json:"reason"`
	IdempotencyKey         string `json:"idempotency_key,optional"`
	RedactedPayload        string `json:"redacted_payload,optional"`
	RedactedDiff           string `json:"redacted_diff,optional"`
}

type RequestInfo {
	Id                   string `json:"id"`
	RequestNo            string `json:"request_no"`
	Type                 string `json:"type"`
	Status               string `json:"status"`
	RequesterRole        string `json:"requester_role"`
	RequiredApproverRole string `json:"required_approver_role,optional"`
	ApprovalRule         string `json:"approval_rule,optional"`
}

type RequestPath {
	RequestId string `path:"requestId"`
}

type RequestDecisionRequest {
	RequestId string `path:"requestId"`
	Reason    string `json:"reason"`
}
```

Add routes:

```go
@handler CancelRequest
post /requests/:requestId/cancel (RequestDecisionRequest) returns (RequestResponse)

@handler RetryRequest
post /requests/:requestId/retry (RequestDecisionRequest) returns (RequestResponse)
```

`RedactedPayload` and `RedactedDiff` are JSON strings; the logic validates they are valid JSON and stores them as JSONB bytes. If omitted, store `{}`.

## Workflow Semantics

- `POST /requests` creates a `draft` request after validating actor scope and policy.
- Request type mapping:
  - `change_config` uses policy action `edit_fragment`.
  - `view_secret` uses policy action `request_view_secret`.
  - `rotate_secret` uses policy action `rotate_secret`.
  - `restore` uses policy action `restore`.
- Policy `denied` returns `403 permission_denied` and does not create a request.
- `submit` from `draft`:
  - policy `allowed` transitions via `direct_approve` to `approved`, sets `submitted_at` and `approved_at`, creates an `approved` decision, creates `request.submitted` and `request.approved` steps, and writes audit.
  - policy `request_required` transitions via `submit_for_approval` to `pending_approval`, sets `submitted_at`, creates a `request.submitted` step, and writes audit.
  - policy `denied` returns `403 permission_denied`.
- `approve` from `pending_approval` requires policy action `approve_request` to return `approve_only`; self-approval is rejected with `403 permission_denied`.
- `reject` from `pending_approval` requires the same approval authorization and creates a `rejected` decision.
- `cancel` is allowed for the requester while request is `draft` or `pending_approval`; SRE/admin can cancel within scope.
- `retry` transitions `failed -> draft` through `prepare_retry`; execution states are otherwise Module 08 concerns.
- Invalid state transitions return `409 invalid_state_transition`.

## Error Semantics

- Missing or expired session: `401 {"error":{"code":"unauthenticated","message":"authentication required"}}`.
- Suspended user session: `403 {"error":{"code":"user_suspended","message":"user is suspended"}}`.
- Actor lacks scope or policy permission: `403 {"error":{"code":"permission_denied","message":"permission denied"}}`.
- Self-approval attempt: `403 {"error":{"code":"permission_denied","message":"permission denied"}}`.
- Unknown service/environment/source/fragment/request: `404 {"error":{"code":"not_found","message":"not found"}}`.
- Invalid input or malformed redacted JSON: `400 {"error":{"code":"invalid_request","message":"invalid request"}}`.
- Invalid state transition: `409 {"error":{"code":"invalid_state_transition","message":"invalid state transition"}}`.
- Missing auth or repository wiring: `503` with `auth_unavailable` or `service_unavailable`.

## Task 1: API Contract And go-zero Regeneration

**Files:**
- Modify: `apps/api/api/configcenter.api`
- Regenerate: `apps/api/internal/types/types.go`
- Regenerate: `apps/api/internal/handler/routes.go`
- Create/Regenerate: `apps/api/internal/handler/requests/cancelrequesthandler.go`
- Create/Regenerate: `apps/api/internal/handler/requests/retryrequesthandler.go`
- Create/Regenerate: `apps/api/internal/logic/requests/cancelrequestlogic.go`
- Create/Regenerate: `apps/api/internal/logic/requests/retryrequestlogic.go`

- [ ] **Step 1: Confirm current API is missing cancel/retry and redacted request fields**

Run:

```bash
cd apps/api
rg -n "CancelRequest|RetryRequest|RedactedPayload|IdempotencyKey" api/configcenter.api internal/types internal/handler/requests internal/logic/requests
```

Expected: no matches for `CancelRequest`, `RetryRequest`, `RedactedPayload`, or `IdempotencyKey`.

- [ ] **Step 2: Update `configcenter.api`**

Add the request fields and cancel/retry routes from "API Contract Target". Keep existing route names and groups intact.

- [ ] **Step 3: Validate and regenerate**

Run:

```bash
cd apps/api
goctl api validate --api api/configcenter.api
goctl api go --api api/configcenter.api --dir .
```

Expected: validation succeeds and new cancel/retry request handler/logic stubs are generated.

- [ ] **Step 4: Compile generated request packages**

Run:

```bash
cd apps/api
go test ./internal/types ./internal/handler/requests ./internal/logic/requests
```

Expected: packages compile with scaffolds before workflow tests are added.

## Task 2: Request Logic RED Tests

**Files:**
- Create: `apps/api/internal/logic/requests/requestslogic_test.go`

- [ ] **Step 1: Write failing create and submit tests**

Create tests that prove:

- `CreateRequest` requires an authenticated actor.
- `CreateRequest` resolves service/environment/source and stores a draft request with redacted JSON.
- `CreateRequest` rejects policy `denied`.
- `SubmitRequest` moves a dev non-QA dev request to `pending_approval`.
- `SubmitRequest` moves an elevated non-QA dev request to `approved` and creates an approval decision.

Use fake repositories implementing `AuthSessionRepository`, `RegistryRepository`, `UserRepository`, `RequestRepository`, and `AuditRepository`. Use fixed `now` and `newID` overrides so generated IDs are deterministic.

- [ ] **Step 2: Run tests and verify red**

Run:

```bash
cd apps/api
go test ./internal/logic/requests -run 'TestCreateRequest|TestSubmitRequest' -count=1
```

Expected: fail because request logic methods do not accept `*http.Request`, errors are undefined, and scaffolds return nil.

## Task 3: Request Logic Helpers And Create Workflow

**Files:**
- Create: `apps/api/internal/logic/requests/authz.go`
- Create: `apps/api/internal/logic/requests/mapping.go`
- Create: `apps/api/internal/logic/requests/ids.go`
- Modify: `apps/api/internal/logic/requests/createrequestlogic.go`

- [ ] **Step 1: Implement shared auth/repository helpers**

Create helper errors and functions equivalent to Module 06 registry auth helpers:

- `ErrPermissionDenied`
- `ErrInvalidRequest`
- `ErrInvalidStateTransition`
- `ErrUnauthenticated`
- `ErrNotFound`
- `ErrAuthRuntimeUnavailable`
- `ErrRepositoryUnavailable`
- `currentActor`
- `requestRepositories`
- `mapSessionError`
- `mapRegistryError`
- `hasScopeAccess`
- `selectedScopedRole`

- [ ] **Step 2: Implement mapping helpers**

Implement:

- `mapRequest(db.Request) types.RequestInfo`
- `nullableText`
- `nullableTimestamptz`
- `jsonBytesOrDefault`
- `policyActionForRequestType`
- `domainRequestType`
- `statusTimestampParams`

- [ ] **Step 3: Implement deterministic ID hooks**

Create:

```go
var now = time.Now

var newID = func(prefix string) string {
	return fmt.Sprintf("%s_%d", prefix, time.Now().UnixNano())
}
```

- [ ] **Step 4: Implement `CreateRequest`**

Change signature to:

```go
func (l *CreateRequestLogic) CreateRequest(r *http.Request, req *types.CreateRequestBody) (*types.RequestResponse, error)
```

Implementation must authenticate, validate request type/reason/service/environment/source, validate source belongs to the service/environment, validate fragment belongs to source if provided, evaluate policy, reject denied, store draft request, create `request.created` step, and create audit event.

- [ ] **Step 5: Verify create tests green**

Run:

```bash
cd apps/api
go test ./internal/logic/requests -run TestCreateRequest -count=1
```

Expected: create tests pass.

## Task 4: Submit, Approve, Reject, Cancel, Retry Workflow

**Files:**
- Create: `apps/api/internal/logic/requests/workflow.go`
- Modify: `apps/api/internal/logic/requests/submitrequestlogic.go`
- Modify: `apps/api/internal/logic/requests/approverequestlogic.go`
- Modify: `apps/api/internal/logic/requests/rejectrequestlogic.go`
- Modify: `apps/api/internal/logic/requests/cancelrequestlogic.go`
- Modify: `apps/api/internal/logic/requests/retryrequestlogic.go`
- Modify: `apps/api/internal/logic/requests/requestslogic_test.go`

- [ ] **Step 1: Add failing workflow tests**

Add tests proving:

- invalid submit from `approved` returns `ErrInvalidStateTransition`.
- approve from `pending_approval` updates status to `approved` and creates an `approved` decision.
- requester self-approval is rejected.
- reject from `pending_approval` updates status to `rejected` and creates a `rejected` decision.
- cancel from `draft` or `pending_approval` updates status to `cancelled`.
- retry from `failed` updates status to `draft`.

- [ ] **Step 2: Run workflow tests and verify red**

Run:

```bash
cd apps/api
go test ./internal/logic/requests -run 'TestSubmitRequest|TestApproveRequest|TestRejectRequest|TestCancelRequest|TestRetryRequest' -count=1
```

Expected: fail because workflow methods are not implemented.

- [ ] **Step 3: Implement reusable transition helper**

Create `transitionRequest` that loads request, resolves service/environment, checks actor scope, applies `requeststate.Apply`, updates status timestamps, creates a step, optionally creates a decision, and writes audit.

- [ ] **Step 4: Implement submit/approve/reject/cancel/retry logic**

Each logic method accepts `*http.Request` and path/body request struct. Use `requeststate` events:

- submit: `submit_for_approval` or `direct_approve`
- approve: `approve`
- reject: `reject`
- cancel: `cancel`
- retry: `prepare_retry`

- [ ] **Step 5: Verify workflow tests green**

Run:

```bash
cd apps/api
go test ./internal/logic/requests -count=1
```

Expected: pass.

## Task 5: Handler Error Mapping

**Files:**
- Create: `apps/api/internal/handler/requests/errors.go`
- Modify: request handlers under `apps/api/internal/handler/requests`
- Create: `apps/api/internal/handler/requests/requestshandler_test.go`

- [ ] **Step 1: Write failing handler tests**

Cover:

- missing session returns `401 unauthenticated`.
- invalid request JSON/body returns `400 invalid_request`.
- invalid state transition returns `409 invalid_state_transition`.
- successful create returns `200`.

- [ ] **Step 2: Run handler tests and verify red**

Run:

```bash
cd apps/api
go test ./internal/handler/requests -count=1
```

Expected: fail because handlers call old logic signatures and no stable request error writer exists.

- [ ] **Step 3: Implement request error writer**

Mirror users/registry handler style and map all errors listed in "Error Semantics".

- [ ] **Step 4: Update request handlers**

Pass `*http.Request` to logic and call `writeRequestsError` before falling back to `httpx.ErrorCtx`.

- [ ] **Step 5: Verify handler tests green**

Run:

```bash
cd apps/api
go test ./internal/handler/requests -count=1
```

Expected: pass.

## Task 6: Full Verification, Commit, And Local Merge

**Files:**
- No source changes unless verification finds defects.

- [ ] **Step 1: Run focused Go tests**

Run:

```bash
cd apps/api
go test ./internal/logic/requests ./internal/handler/requests ./internal/domain/requeststate
```

Expected: pass.

- [ ] **Step 2: Run full API tests**

Run:

```bash
cd apps/api
go test ./...
```

Expected: pass.

- [ ] **Step 3: Run root contract tests**

Run:

```bash
npm test
```

Expected: pass. If root tests fail because of pre-existing user UI/prototype changes, do not modify those files; report the exact failure.

- [ ] **Step 4: Inspect status before staging**

Run:

```bash
git status --short
```

Expected: Module 07 files appear alongside pre-existing user PRD/UI/prototype/screenshot/OpenSpec changes. Stage only Module 07 backend and plan files.

- [ ] **Step 5: Commit Module 07**

Run:

```bash
git add docs/superpowers/plans/2026-04-29-config-center-backend-module-07-request-and-built-in-approval-workflow.md \
  apps/api/api/configcenter.api \
  apps/api/internal/types/types.go \
  apps/api/internal/handler/routes.go \
  apps/api/internal/handler/requests \
  apps/api/internal/logic/requests
git commit -m "feat: implement request approval workflow"
```

Expected: commit succeeds without staging unrelated docs/prototype/screenshot/OpenSpec changes.

- [ ] **Step 6: Merge back to main locally**

Run:

```bash
git switch main
git merge --no-ff codex/config-center-backend-module-07 -m "merge: config center backend module 07"
```

Expected: Module 07 merge commit exists on local `main`. Do not push.

## Self-Review

- Spec coverage: create/submit/approve/reject/cancel/retry, policy decisions, request decisions, request steps, audit events, and invalid transition `409` are covered.
- Placeholder scan: no `TBD`, `TODO`, or unspecified edge-case instruction is needed to complete the module.
- Type consistency: API names match generated go-zero naming; request status strings match `internal/domain/requeststate`; policy decisions match `internal/domain/policy`.
