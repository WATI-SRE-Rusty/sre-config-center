# Config Center Backend Module 05 Users Roles And Policy APIs Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Status:** Completed and merged to `main`.

**Merged commit:** `b89189d merge: config center backend module 05`

**Goal:** Implement authenticated Users & Roles APIs and replace the temporary policy evaluation stub with session-derived, repository-backed policy evaluation.

**Architecture:** Keep go-zero handlers thin and place reusable auth/session actor resolution in `internal/authruntime`. Keep persistence behind `internal/repository` interfaces and generated sqlc queries. Use existing pure domain policy rules from `internal/domain/policy`; this module only wires real actor role, scope, service, and environment context into those rules.

**Tech Stack:** Go 1.24, go-zero 1.9.x, goctl 1.10.1, PostgreSQL, sqlc v1.29.0, pgx/v5, Go `testing`.

---

## Source Documents

- `docs/superpowers/specs/2026-04-29-config-center-backend-implementation-spec-design.md`
- `docs/superpowers/plans/2026-04-29-config-center-backend-module-roadmap.md`
- `docs/superpowers/plans/2026-04-29-config-center-backend-module-04-auth-and-session-runtime.md`
- `docs/tech-design.md`
- `apps/api/api/configcenter.api`

## Current Baseline

- Module 05 is merged to `main`.
- Auth/session runtime exposes current actor resolution and rejects suspended users.
- `ServiceContext.Auth` is nil when auth is disabled or unavailable.
- `GET /api/v1/auth/session` resolves sessions through `sessions` and active global `role_assignments`.
- `POST /api/v1/policies/evaluate` uses the authenticated actor, registry service/environment context, active role assignments, and domain policy evaluator.
- The API contract exposes `/api/v1/users` read/update routes and `/api/v1/users/:userId/roles`.

## Non-Goals

- Do not implement request creation, approval, execution, or secret-view flows in this module.
- Do not add production frontend code.
- Do not add machine-to-machine auth.
- Do not implement per-field policy editing UI or custom policy storage.
- Do not change the Module 04 Google OIDC flow except for reusable actor/session helpers and suspended-user handling.

## File Structure

- Modify `apps/api/api/configcenter.api`: add user/role request and response types plus `/api/v1/users` routes.
- Regenerate go-zero transport files under `apps/api/internal/types`, `apps/api/internal/handler`, and `apps/api/internal/logic`.
- Create `apps/api/queries/users.sql`: user list/detail/status update, role assignment list, role assignment revoke/create helper queries.
- Modify generated sqlc files under `apps/api/internal/repository/db`.
- Modify `apps/api/internal/repository/interfaces.go`: add `Users()` repository and expose role/user methods.
- Modify `apps/api/internal/repository/postgres.go`: wire the new repository accessor.
- Add tests in `apps/api/internal/repository/postgres_test.go` for compile-time repository coverage.
- Modify `apps/api/internal/authruntime`: add current-actor/session helper and suspended-user behavior.
- Create `apps/api/internal/logic/users/*.go` implementations and focused tests.
- Modify `apps/api/internal/logic/policy/evaluatepolicylogic.go` and tests to use current actor and registry context.
- Add thin handler error mapping tests where go-zero defaults would expose unstable status codes.

## API Contract Target

Extend `configcenter.api` with these types:

```go
type UserSummary {
	Id                 string            `json:"id"`
	Email              string            `json:"email"`
	DisplayName        string            `json:"display_name"`
	AvatarUrl          string            `json:"avatar_url,optional"`
	Role               string            `json:"role"`
	Status             string            `json:"status"`
	CreatedFrom        string            `json:"created_from"`
	FirstLoginAt       string            `json:"first_login_at,optional"`
	LastLoginAt        string            `json:"last_login_at,optional"`
	PermissionsSummary PermissionSummary `json:"permissions_summary"`
}

type UserListResponse {
	Users []UserSummary `json:"users"`
}

type UserResponse {
	User UserSummary `json:"user"`
}

type UserPath {
	UserId string `path:"userId"`
}

type UpdateUserRequest {
	Status      string `json:"status,optional"`
	DisplayName string `json:"display_name,optional"`
}

type RoleAssignmentInfo {
	Id              string `json:"id"`
	Role            string `json:"role"`
	ScopeType       string `json:"scope_type"`
	ServiceName     string `json:"service_name,optional"`
	EnvironmentName string `json:"environment_name,optional"`
	GrantedBy       string `json:"granted_by,optional"`
	GrantedAt       string `json:"granted_at"`
}

type UserRolesResponse {
	UserId string               `json:"user_id"`
	Roles  []RoleAssignmentInfo `json:"roles"`
}

type UpdateUserRolesRequest {
	UserId string               `path:"userId"`
	Roles  []RoleAssignmentInfo `json:"roles"`
	Reason string               `json:"reason"`
}
```

Add routes:

```go
@server (
	group:  users
	prefix: /api/v1
)
service configcenter {
	@handler ListUsers
	get /users returns (UserListResponse)

	@handler GetUser
	get /users/:userId (UserPath) returns (UserResponse)

	@handler UpdateUser
	patch /users/:userId (UpdateUserRequest) returns (UserResponse)

	@handler GetUserRoles
	get /users/:userId/roles (UserPath) returns (UserRolesResponse)

	@handler UpdateUserRoles
	put /users/:userId/roles (UpdateUserRolesRequest) returns (UserRolesResponse)
}
```

## Repository Query Target

Create `apps/api/queries/users.sql`:

```sql
-- name: ListUsers :many
SELECT *
FROM users
ORDER BY lower(email);

-- name: GetUserByID :one
SELECT *
FROM users
WHERE id = $1;

-- name: UpdateUserProfileAndStatus :one
UPDATE users
SET
    display_name = COALESCE(sqlc.narg(display_name), display_name),
    status = COALESCE(sqlc.narg(status), status),
    updated_at = $2
WHERE id = $1
RETURNING *;

-- name: RevokeActiveRoleAssignmentsForUser :exec
UPDATE role_assignments
SET revoked_at = $2
WHERE user_id = $1
  AND revoked_at IS NULL;

-- name: ListActiveRoleAssignmentsForUser :many
SELECT *
FROM role_assignments
WHERE user_id = $1
  AND revoked_at IS NULL
ORDER BY scope_type, service_name, environment_name, granted_at DESC, id DESC;
```

Reuse existing `CreateRoleAssignment` for inserts unless sqlc naming requires a users-specific create query.

## Error Semantics

- Missing or expired session: `401` with `{"error":{"code":"unauthenticated","message":"authentication required"}}`.
- Suspended user session: `403` with `{"error":{"code":"user_suspended","message":"user is suspended"}}`.
- Current actor lacks `manage_users`: `403` with `{"error":{"code":"permission_denied","message":"permission denied"}}`.
- Missing service/environment in policy evaluation: `404` with stable `not_found`.
- Invalid role/status/action request: `400` with stable `invalid_request`.
- Policy decision `denied` is a successful `200` response because the endpoint answers an authorization question.

## Task 1: API Contract And go-zero Regeneration

**Files:**
- Modify: `apps/api/api/configcenter.api`
- Regenerate: `apps/api/internal/types/types.go`
- Regenerate: `apps/api/internal/handler/routes.go`
- Create/Regenerate: `apps/api/internal/handler/users/*.go`
- Create/Regenerate: `apps/api/internal/logic/users/*.go`

- [ ] **Step 1: Add failing API contract expectation**

Run:

```bash
cd apps/api
rg -n "UserListResponse|ListUsers|UpdateUserRoles" api/configcenter.api
```

Expected: no matches before this task.

- [ ] **Step 2: Modify `configcenter.api`**

Add the API types and `users` route group from the "API Contract Target" section above. Keep existing auth, registry, policy, requests, and secretviews groups unchanged.

- [ ] **Step 3: Validate API contract**

Run:

```bash
cd apps/api
goctl api validate --api api/configcenter.api
```

Expected: `api format ok`.

- [ ] **Step 4: Regenerate go-zero files**

Run:

```bash
cd apps/api
goctl api go --api api/configcenter.api --dir .
```

Expected: generated `internal/types/types.go`, `internal/handler/users/*`, `internal/logic/users/*`, and updated `internal/handler/routes.go`.

- [ ] **Step 5: Ensure generated code compiles before implementation**

Run:

```bash
cd apps/api
go test ./internal/types ./internal/handler/users ./internal/logic/users -count=1
```

Expected: pass or fail only because generated user logic contains placeholder nil responses. Compile errors from bad API types must be fixed in this task.

- [ ] **Step 6: Commit**

```bash
git add apps/api/api/configcenter.api apps/api/internal/types/types.go apps/api/internal/handler/routes.go apps/api/internal/handler/users apps/api/internal/logic/users
git commit -m "feat: add users api contract"
```

## Task 2: Users Repository Foundation

**Files:**
- Create: `apps/api/queries/users.sql`
- Modify generated: `apps/api/internal/repository/db/*.go`
- Modify: `apps/api/internal/repository/interfaces.go`
- Modify: `apps/api/internal/repository/postgres.go`
- Modify: `apps/api/internal/repository/postgres_test.go`

- [ ] **Step 1: Write repository interface compile test first**

Update the existing `TestPostgresRepositoriesExposeBoundaries` in `apps/api/internal/repository/postgres_test.go` to include:

```go
var _ UserRepository = repos.Users()
```

Run:

```bash
cd apps/api
go test ./internal/repository -run TestPostgresRepositoriesExposeBoundaries -count=1
```

Expected: FAIL because `Users()` and `UserRepository` do not exist yet.

- [ ] **Step 2: Add SQL queries**

Create `apps/api/queries/users.sql` with the SQL from "Repository Query Target".

- [ ] **Step 3: Generate sqlc output**

Run:

```bash
cd apps/api
sqlc generate
```

Expected: generated `internal/repository/db/users.sql.go` and updated `querier.go`.

- [ ] **Step 4: Add repository interfaces**

Add to `apps/api/internal/repository/interfaces.go`:

```go
type Repositories interface {
	AuthSessions() AuthSessionRepository
	Registry() RegistryRepository
	Requests() RequestRepository
	SecretViews() SecretViewRepository
	Audit() AuditRepository
	Versions() VersionRepository
	Users() UserRepository
}

type UserRepository interface {
	ListUsers(ctx context.Context) ([]db.User, error)
	GetUserByID(ctx context.Context, id string) (db.User, error)
	UpdateUserProfileAndStatus(ctx context.Context, arg db.UpdateUserProfileAndStatusParams) (db.User, error)
	ListActiveRoleAssignmentsForUser(ctx context.Context, userID string) ([]db.RoleAssignment, error)
	RevokeActiveRoleAssignmentsForUser(ctx context.Context, arg db.RevokeActiveRoleAssignmentsForUserParams) error
	CreateRoleAssignment(ctx context.Context, arg db.CreateRoleAssignmentParams) (db.RoleAssignment, error)
}
```

- [ ] **Step 5: Wire postgres repository**

Update `apps/api/internal/repository/postgres.go` to follow the existing repository wrapper pattern:

```go
type PostgresRepositories struct {
	authSessions AuthSessionRepository
	registry     RegistryRepository
	requests     RequestRepository
	secretViews  SecretViewRepository
	audit        AuditRepository
	versions     VersionRepository
	users        UserRepository
}

type userRepository struct {
	*db.Queries
}

func NewPostgresRepositoriesWithQuerier(q db.DBTX) *PostgresRepositories {
	queries := db.New(q)

	return &PostgresRepositories{
		authSessions: authSessionRepository{Queries: queries},
		registry:     registryRepository{Queries: queries},
		requests:     requestRepository{Queries: queries},
		secretViews:  secretViewRepository{Queries: queries},
		audit:        auditRepository{Queries: queries},
		versions:     versionRepository{Queries: queries},
		users:        userRepository{Queries: queries},
	}
}

func (r *PostgresRepositories) Users() UserRepository { return r.users }
```

- [ ] **Step 6: Verify repository and sqlc**

Run:

```bash
cd apps/api
sqlc compile
sqlc diff
go test ./internal/repository -count=1
```

Expected: all pass, `sqlc diff` produces no migration drift.

- [ ] **Step 7: Commit**

```bash
git add apps/api/queries/users.sql apps/api/internal/repository/db apps/api/internal/repository/interfaces.go apps/api/internal/repository/postgres.go apps/api/internal/repository/postgres_test.go
git commit -m "feat: add users repository"
```

## Task 3: Auth Actor And Session Guards

**Files:**
- Modify: `apps/api/internal/authruntime/runtime.go`
- Modify: `apps/api/internal/authruntime/runtime_test.go`
- Modify: `apps/api/internal/authruntime/session.go`
- Modify: `apps/api/internal/authruntime/session_test.go`

- [ ] **Step 1: Write failing actor tests**

Add tests proving:

```go
func TestRuntimeCurrentActorReturnsActiveUser(t *testing.T) {
	// request has cc_session cookie
	// fake repository returns active row with Role "sre"
	// CurrentActor returns UserID, Email, Role, Status.
}

func TestRuntimeCurrentActorRejectsSuspendedUser(t *testing.T) {
	// fake repository returns suspended row or no active row
	// CurrentActor returns ErrUserSuspended when status is suspended.
}
```

Run:

```bash
cd apps/api
go test ./internal/authruntime -run 'TestRuntimeCurrentActor|TestSessionRejectsSuspended' -count=1
```

Expected: FAIL because `CurrentActor` and `ErrUserSuspended` do not exist.

- [ ] **Step 2: Add actor type and errors**

Add to `apps/api/internal/authruntime/runtime.go`:

```go
var ErrUserSuspended = errors.New("user is suspended")

type Actor struct {
	UserID string
	Email  string
	Role   string
	Status string
}

func (r *Runtime) CurrentActor(req *http.Request) (Actor, error) {
	_, row, err := r.lookupSessionFromCookie(req)
	if err != nil {
		return Actor{}, err
	}
	if row.Status != "active" {
		return Actor{}, ErrUserSuspended
	}
	return Actor{
		UserID: row.UserID,
		Email:  row.Email,
		Role:   row.Role,
		Status: row.Status,
	}, nil
}
```

Import `errors` if needed. Preserve existing `GetSession` behavior.

- [ ] **Step 3: Ensure suspended users cannot use existing sessions**

If `GetActiveSessionByHash` already filters `users.status = 'active'`, add a test that a suspended user is treated as unauthenticated because lookup returns no row. If tests use a fake row with `Status: "suspended"`, `CurrentActor` must return `ErrUserSuspended`.

- [ ] **Step 4: Verify**

Run:

```bash
cd apps/api
go test ./internal/authruntime -count=1
```

Expected: pass.

- [ ] **Step 5: Commit**

```bash
git add apps/api/internal/authruntime/runtime.go apps/api/internal/authruntime/runtime_test.go apps/api/internal/authruntime/session.go apps/api/internal/authruntime/session_test.go
git commit -m "feat: add auth actor session guard"
```

## Task 4: Users Logic And Response Mapping

**Files:**
- Modify: `apps/api/internal/logic/users/*.go`
- Create: `apps/api/internal/logic/users/userslogic_test.go`
- Modify: `apps/api/internal/types/types.go` only if contract regeneration missed fields.

- [ ] **Step 1: Write failing logic tests**

Create tests with fake `repository.UserRepository` and `repository.AuditRepository` implementations plus a real `authruntime.Runtime` backed by the existing fake auth session repository pattern. Prove:

```go
func TestListUsersRequiresManageUsers(t *testing.T) {
	// Actor role dev => permission_denied.
}

func TestListUsersReturnsPermissionSummary(t *testing.T) {
	// Actor role sre; repository returns dev and admin users.
	// response includes can_manage_users true for admin, false for dev.
}

func TestUpdateUserRejectsEmailMutation(t *testing.T) {
	// UpdateUserRequest has no email field, and logic never writes email.
}

func TestUpdateUserSuspendsUser(t *testing.T) {
	// status active -> suspended through UpdateUserProfileAndStatus.
}

func TestUpdateUserRolesRevokesAndCreatesAssignmentsAndAudits(t *testing.T) {
	// actor admin; request roles contain global sre.
	// existing active assignments revoked, new assignment inserted, audit created.
}
```

Run:

```bash
cd apps/api
go test ./internal/logic/users -count=1
```

Expected: FAIL because generated logic methods are placeholders.

- [ ] **Step 2: Add user mapping helpers**

Add helpers in `apps/api/internal/logic/users/mapping.go`:

```go
func userSummaryFromDB(user db.User) types.UserSummary {
	summary := policy.SummaryForRole(policy.Role(user.Role))
	return types.UserSummary{
		Id:          user.ID,
		Email:       user.Email,
		DisplayName: user.DisplayName,
		AvatarUrl:   textValue(user.AvatarUrl),
		Role:        user.Role,
		Status:      user.Status,
		CreatedFrom: user.CreatedFrom,
		FirstLoginAt: timeValue(user.FirstLoginAt).Format(time.RFC3339),
		LastLoginAt:  timeValue(user.LastLoginAt).Format(time.RFC3339),
		PermissionsSummary: types.PermissionSummary{
			CanManageUsers:        summary.CanManageUsers,
			CanDirectApply:        summary.CanDirectApply,
			CanViewSecretDirectly: summary.CanViewSecretDirectly,
			CanApproveRequests:    summary.CanApproveRequests,
		},
	}
}
```

If optional timestamp fields should be omitted when invalid, return empty string when `pgtype.Timestamptz.Valid` is false.

- [ ] **Step 3: Add authorization helper**

Add `apps/api/internal/logic/users/authz.go`:

```go
var ErrPermissionDenied = errors.New("permission denied")
var ErrInvalidRequest = errors.New("invalid request")

func requireManageUsers(actor authruntime.Actor) error {
	out := policy.Evaluate(policy.Input{
		ActorRole:      policy.Role(actor.Role),
		Action:         policy.ActionManageUsers,
		HasScopeAccess: true,
	})
	if out.Decision != policy.DecisionAllowed {
		return ErrPermissionDenied
	}
	return nil
}
```

- [ ] **Step 4: Implement generated logic methods**

Each users logic method must:

1. Resolve actor through `svcCtx.Auth.CurrentActor(req)`.
2. Require `manage_users`.
3. Use `svcCtx.Repositories.Users()`.
4. Return typed API responses.

For `UpdateUserRoles`, revoke existing active assignments first, then insert requested assignments with:

```go
db.CreateRoleAssignmentParams{
	ID:              newID("ra"),
	UserID:          req.UserId,
	Role:            role.Role,
	ScopeType:       role.ScopeType,
	ServiceName:     text(role.ServiceName),
	EnvironmentName: text(role.EnvironmentName),
	GrantedBy:       text(actor.UserID),
	GrantedAt:       timestamptz(now()),
}
```

Keep ID/time generation injectable in tests by package variables:

```go
var now = time.Now
var newID = func(prefix string) string {
	return fmt.Sprintf("%s_%d", prefix, time.Now().UnixNano())
}
```

- [ ] **Step 5: Write audit events for role changes and user status changes**

Use `svcCtx.Repositories.Audit().CreateAuditEvent` with:

```go
Action: "user.roles_updated" or "user.updated"
Result: "succeeded"
ActorUserID: actor.UserID
ActorEmail: actor.Email
ActorRole: actor.Role
RedactedMetadata: JSON containing target_user_id, status, role_count, reason
```

Do not include secret or OAuth material.

- [ ] **Step 6: Verify**

Run:

```bash
cd apps/api
go test ./internal/logic/users -count=1
go test ./internal/logic/users ./internal/authruntime -count=1
```

Expected: pass.

- [ ] **Step 7: Commit**

```bash
git add apps/api/internal/logic/users apps/api/internal/types/types.go
git commit -m "feat: implement users and roles logic"
```

## Task 5: Users Handlers And Stable Error Mapping

**Files:**
- Modify: `apps/api/internal/handler/users/*.go`
- Create: `apps/api/internal/handler/users/usershandler_test.go`

- [ ] **Step 1: Write failing handler tests**

Tests should prove:

```go
func TestUsersHandlersMapUnauthenticatedTo401(t *testing.T) {}
func TestUsersHandlersMapPermissionDeniedTo403(t *testing.T) {}
func TestUsersHandlersMapUserSuspendedTo403(t *testing.T) {}
func TestListUsersHandlerWritesJSON(t *testing.T) {}
```

Run:

```bash
cd apps/api
go test ./internal/handler/users -count=1
```

Expected: FAIL until handlers call logic with `*http.Request` and map expected errors.

- [ ] **Step 2: Add error writer**

Create `apps/api/internal/handler/users/errors.go` with stable JSON mapping:

```go
func writeUsersError(w http.ResponseWriter, err error) bool {
	switch {
	case errors.Is(err, logicauth.ErrUnauthenticated):
		writeJSONError(w, http.StatusUnauthorized, "unauthenticated", "authentication required")
		return true
	case errors.Is(err, authruntime.ErrUserSuspended):
		writeJSONError(w, http.StatusForbidden, "user_suspended", "user is suspended")
		return true
	case errors.Is(err, logicusers.ErrPermissionDenied):
		writeJSONError(w, http.StatusForbidden, "permission_denied", "permission denied")
		return true
	case errors.Is(err, logicusers.ErrInvalidRequest):
		writeJSONError(w, http.StatusBadRequest, "invalid_request", "invalid request")
		return true
	default:
		return false
	}
}
```

- [ ] **Step 3: Update generated handlers**

Make handlers pass `r` into logic methods and call `writeUsersError` before `httpx.ErrorCtx`. For successful responses use `httpx.OkJsonCtx`.

- [ ] **Step 4: Verify**

Run:

```bash
cd apps/api
go test ./internal/handler/users ./internal/logic/users -count=1
```

Expected: pass.

- [ ] **Step 5: Commit**

```bash
git add apps/api/internal/handler/users apps/api/internal/logic/users
git commit -m "feat: wire users handlers"
```

## Task 6: Repository-Backed Policy Evaluate

**Files:**
- Modify: `apps/api/internal/logic/policy/evaluatepolicylogic.go`
- Modify: `apps/api/internal/logic/policy/evaluatepolicylogic_test.go`
- Modify: `apps/api/internal/handler/policy/evaluatepolicyhandler.go`
- Create: `apps/api/internal/handler/policy/policyhandler_test.go`

- [ ] **Step 1: Write failing policy logic tests**

Update policy tests to prove:

```go
func TestEvaluatePolicyUsesSessionActorRole(t *testing.T) {
	// Actor role sre, prod restore => allowed.
	// Response ActorRole == "sre".
}

func TestEvaluatePolicyUsesRegistryEnvironmentContext(t *testing.T) {
	// Environment has Stage "dev" and IsQaEnvironment true.
	// QA role edit_fragment => request_required with qa_dev_requires_sre.
}

func TestEvaluatePolicyDeniesWhenActorHasNoScopeAccess(t *testing.T) {
	// User role assignment does not match service/environment.
	// Response Decision == denied, no transport error.
}

func TestEvaluatePolicyRequiresSession(t *testing.T) {
	// Missing session returns unauthenticated error.
}
```

Run:

```bash
cd apps/api
go test ./internal/logic/policy -count=1
```

Expected: FAIL because current implementation hard-codes `dev` and `HasScopeAccess=true`.

- [ ] **Step 2: Add action alias mapping**

Extend `toDomainAction` to support API/spec aliases:

```go
case "submit_change_request", "edit_fragment":
	return policydomain.ActionEditFragment
case "direct_apply":
	return policydomain.ActionDirectApply
case "view_secret", "request_view_secret":
	return policydomain.ActionRequestSecret
case "direct_view_secret":
	return policydomain.ActionDirectSecret
case "rotate_secret":
	return policydomain.ActionRotateSecret
case "restore":
	return policydomain.ActionRestore
case "manage_users":
	return policydomain.ActionManageUsers
```

- [ ] **Step 3: Resolve current actor and environment**

Change logic signature to:

```go
func (l *EvaluatePolicyLogic) EvaluatePolicy(r *http.Request, req *types.PolicyEvaluateRequest) (*types.PolicyEvaluateResponse, error)
```

Implementation:

1. `actor, err := l.svcCtx.Auth.CurrentActor(r)`.
2. Lookup service by `req.Service` through `Repositories.Registry().GetActiveServiceByName`.
3. Lookup environment by service ID and `req.Environment`.
4. Load actor role assignments through `Repositories.Users().ListActiveRoleAssignmentsForUser(actor.UserID)`.
5. Compute `HasScopeAccess`:
   - `global` assignment matches all scopes.
   - `service` assignment matches same service.
   - `service_environment` assignment matches service and environment.
   - The role used should be the most specific matching assignment; fallback to actor role only when actor has a global role from session.

- [ ] **Step 4: Evaluate domain policy**

Call:

```go
output := policydomain.Evaluate(policydomain.Input{
	ActorRole:       selectedRole,
	Action:          toDomainAction(req.Action),
	Stage:           policydomain.Stage(environment.Stage),
	IsQAEnvironment: environment.IsQaEnvironment,
	HasScopeAccess:  hasScopeAccess,
	RequestType:     toDomainRequestType(req.RequestType),
})
```

Return the existing `types.PolicyEvaluateResponse`.

- [ ] **Step 5: Update policy handler error mapping**

The handler should map:

- unauthenticated to `401`
- suspended to `403 user_suspended`
- missing service/environment to `404 not_found`
- invalid request to `400 invalid_request`

Denied policy decisions must still return `200`.

- [ ] **Step 6: Verify**

Run:

```bash
cd apps/api
go test ./internal/logic/policy ./internal/handler/policy -count=1
```

Expected: pass.

- [ ] **Step 7: Commit**

```bash
git add apps/api/internal/logic/policy apps/api/internal/handler/policy
git commit -m "feat: evaluate policy from session context"
```

## Task 7: Full Module Verification

**Files:**
- Verify all Module 05 files.
- Do not stage unrelated dirty docs/prototype/screenshot changes.

- [ ] **Step 1: Format Go files**

Run:

```bash
cd apps/api
gofmt -w internal/authruntime internal/handler internal/logic internal/repository
```

Expected: no unintended non-Module-05 changes.

- [ ] **Step 2: Validate generated API and SQL**

Run:

```bash
cd apps/api
goctl api validate --api api/configcenter.api
sqlc compile
sqlc diff
```

Expected: API format ok; sqlc commands exit 0.

- [ ] **Step 3: Run focused tests**

Run:

```bash
cd apps/api
go test ./internal/authruntime ./internal/repository ./internal/logic/users ./internal/handler/users ./internal/logic/policy ./internal/handler/policy -count=1
```

Expected: pass.

- [ ] **Step 4: Run full backend tests**

Run:

```bash
cd apps/api
go test ./...
```

Expected: pass.

- [ ] **Step 5: Run project API test script**

Run:

```bash
npm run test:api
```

Expected: pass.

- [ ] **Step 6: Verify working tree scope**

Run:

```bash
git status --short
git diff --name-only main...HEAD
```

Expected: Module 05 committed files are on the feature branch. Pre-existing user docs/prototype/screenshot changes may remain unstaged and must not be included in Module 05 commits.

## Review Checklist

- Users list exposes SSO metadata, role, status, last login, and permission summary.
- Role changes produce audit events with redacted metadata.
- Suspended users cannot use existing sessions.
- `POST /api/v1/policies/evaluate` uses the authenticated actor role, service, environment, QA flag, and scope assignments.
- Policy evaluate returns `allowed`, `request_required`, `approve_only`, or `denied` without mutating workflow state.
- go-zero handlers remain thin.
- Business rules remain in `internal/domain/policy`.
- No request workflow, approval workflow, execution, or secret-view implementation is added in this module.

## Completion Notes

- API contract now includes Users & Roles routes and regenerated go-zero transport files.
- `internal/repository` exposes `Users()` with sqlc-backed user and active role-assignment queries.
- User profile/status updates and role replacements write audit events through transaction-backed repository methods.
- User summaries derive effective role and permission summary from the latest active global role assignment, falling back to `users.role`.
- Auth/session runtime exposes `CurrentActor` and maps suspended sessions to stable `403 user_suspended` handler responses.
- `POST /api/v1/policies/evaluate` resolves actor, registry service/environment, active assignments, most-specific scope role, and domain policy decisions without mutating workflow state.
- Final verification after local merge to `main`: `goctl api validate`, `sqlc compile`, `sqlc diff`, focused Go tests, `go test ./...`, and `npm run test:api` all passed.
