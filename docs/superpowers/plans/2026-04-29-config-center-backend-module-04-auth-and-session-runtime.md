# Config Center Backend Module 04 Auth And Session Runtime Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Implement Google OIDC login, local user bootstrap, PostgreSQL-backed browser sessions, secure cookies, CSRF token issuance, current-session lookup, and logout for the Config Center API.

**Architecture:** Keep go-zero handlers thin but allow the auth handlers to pass `http.ResponseWriter` and `*http.Request` into auth logic because login, callback, logout, cookies, and redirects are HTTP runtime concerns. Put reusable session/cookie/CSRF behavior under `apps/api/internal/authruntime`, keep company email validation in the existing `internal/domain/identity` package, keep permission summaries in `internal/domain/policy`, and keep persistence behind `internal/repository`.

**Tech Stack:** Go 1.24.0, go-zero 1.10.1, PostgreSQL/pgx/sqlc repositories, Google OIDC through `github.com/coreos/go-oidc/v3/oidc` and `golang.org/x/oauth2`, Go `testing`, `httptest`.

---

## Source Context

Read before implementation:

- `docs/superpowers/specs/2026-04-29-config-center-backend-implementation-spec-design.md`
- `docs/superpowers/plans/2026-04-29-config-center-backend-module-roadmap.md`
- `docs/superpowers/plans/2026-04-29-config-center-backend-module-02-database-schema-and-repository-foundation.md`
- `docs/superpowers/plans/2026-04-29-config-center-backend-module-03-domain-state-machines-and-policy.md`
- `apps/api/api/configcenter.api`
- `apps/api/internal/repository/interfaces.go`
- `apps/api/internal/domain/identity/email.go`
- `apps/api/internal/domain/policy/permissions.go`

## Scope

In scope:

- Google OIDC start and callback runtime.
- `@clare.ai` domain enforcement during callback.
- Local user bootstrap through `AuthSessionRepository`.
- Opaque session cookie creation and revocation.
- Session lookup for `GET /auth/session`.
- CSRF token derivation for `GET /auth/csrf`.
- Logout clearing cookie and revoking the session row.
- Unit tests with fake OIDC and fake repositories.

Out of scope:

- Frontend login UI.
- Production Google Cloud Console setup.
- Users & Roles management APIs.
- CSRF enforcement middleware for every state-changing endpoint. This module issues CSRF tokens and provides verifier helpers; endpoint enforcement can be wired when write APIs become real.
- Request workflow persistence changes.
- Source adapters.

## File Structure

Create:

```text
apps/api/internal/authruntime/config.go
apps/api/internal/authruntime/cookies.go
apps/api/internal/authruntime/cookies_test.go
apps/api/internal/authruntime/csrf.go
apps/api/internal/authruntime/csrf_test.go
apps/api/internal/authruntime/session.go
apps/api/internal/authruntime/session_test.go
apps/api/internal/authruntime/oidc.go
apps/api/internal/authruntime/oidc_test.go
apps/api/internal/authruntime/runtime.go
apps/api/internal/authruntime/runtime_test.go
apps/api/internal/authruntime/fakes_test.go
```

Modify:

```text
apps/api/etc/configcenter.yaml
apps/api/go.mod
apps/api/go.sum
apps/api/internal/config/config.go
apps/api/internal/handler/auth/getcsrfhandler.go
apps/api/internal/handler/auth/getsessionhandler.go
apps/api/internal/handler/auth/googlecallbackhandler.go
apps/api/internal/handler/auth/googlestarthandler.go
apps/api/internal/handler/auth/logouthandler.go
apps/api/internal/logic/auth/getcsrflogic.go
apps/api/internal/logic/auth/getsessionlogic.go
apps/api/internal/logic/auth/googlecallbacklogic.go
apps/api/internal/logic/auth/googlestartlogic.go
apps/api/internal/logic/auth/logoutlogic.go
apps/api/internal/repository/interfaces.go
apps/api/internal/svc/servicecontext.go
apps/api/queries/sessions.sql
apps/api/internal/repository/db/*.go
```

Do not modify:

```text
apps/api/api/configcenter.api
apps/api/migrations/000001_create_config_center_core.sql
apps/api/internal/domain/requeststate/**
apps/api/internal/domain/secretview/**
apps/api/internal/domain/policy/**
```

## Design Notes

- Cookie value is an opaque random token; PostgreSQL stores only `sha256(token)`.
- CSRF token is derived from session token and `csrf_secret_hash` using HMAC-SHA256. The response never exposes session token or the stored CSRF secret hash.
- Tests should not call Google. Define an OIDC provider interface and fake it in unit tests.
- `GetSession` returns the existing API `SessionResponse` for authenticated sessions. Missing/expired/revoked sessions should return an error that handlers can serialize as unauthenticated.
- First login must not overwrite elevated local role or suspended status. Existing `UpsertGoogleUser` already updates display metadata and last login only on conflict; keep that behavior.
- First login should create a global `dev` role assignment only when the user has no active role assignments. Add sqlc queries for active role assignment lookup before creating a default role assignment.

## Task 1: Baseline And Tooling

**Files:**

- No source changes

- [ ] **Step 1: Confirm branch and dirty worktree**

Run:

```bash
git status --short --branch
```

Expected: branch is `codex/config-center-backend-module-04`. Existing user docs/prototype/screenshot changes may be present and must not be staged or reverted.

- [ ] **Step 2: Verify backend baseline**

Run:

```bash
npm run test:api
cd apps/api && goctl api validate --api api/configcenter.api && go test ./...
```

Expected: all commands pass before auth changes.

- [ ] **Step 3: Add OIDC dependencies**

Run:

```bash
cd apps/api
GOTOOLCHAIN=go1.24.0 go get github.com/coreos/go-oidc/v3/oidc@v3.15.0 golang.org/x/oauth2@v0.34.0
go mod tidy
```

Expected: `apps/api/go.mod` and `apps/api/go.sum` include OIDC and OAuth2 dependencies without downgrading `github.com/zeromicro/go-zero`.

## Task 2: Auth Runtime Config

**Files:**

- Modify: `apps/api/internal/config/config.go`
- Modify: `apps/api/etc/configcenter.yaml`
- Create: `apps/api/internal/authruntime/config.go`

- [ ] **Step 1: Write config validation test**

Create `apps/api/internal/authruntime/config_test.go`:

```go
package authruntime

import "testing"

func TestConfigValidateRequiresOIDCFieldsWhenEnabled(t *testing.T) {
	cfg := Config{Enabled: true, AllowedDomain: "clare.ai"}
	if err := cfg.Validate(); err == nil {
		t.Fatalf("Validate() expected error for missing OIDC fields")
	}
}

func TestConfigValidateAllowsDisabledRuntime(t *testing.T) {
	cfg := Config{Enabled: false, AllowedDomain: "clare.ai", SessionCookieName: "cc_session", SessionTTLHours: 24}
	if err := cfg.Validate(); err != nil {
		t.Fatalf("Validate() error = %v", err)
	}
}
```

- [ ] **Step 2: Run config test and verify failure**

Run:

```bash
cd apps/api
go test ./internal/authruntime -run TestConfigValidate -count=1
```

Expected: fail because `authruntime.Config` does not exist.

- [ ] **Step 3: Add auth config types**

Modify `apps/api/internal/config/config.go`:

```go
type Config struct {
    rest.RestConf
    Database DatabaseConf `json:",optional"`
    Auth     AuthConf     `json:",optional"`
}

type AuthConf struct {
    Enabled           bool   `json:",optional"`
    AllowedDomain     string `json:",default=clare.ai"`
    SessionCookieName string `json:",default=cc_session"`
    SessionTTLHours   int    `json:",default=24"`
    CookieSecure      bool   `json:",default=true"`
    RedirectURL       string `json:",optional"`
    AppRedirectURL    string `json:",optional"`
    GoogleClientID    string `json:",optional"`
    GoogleClientSecret string `json:",optional"`
    GoogleScopes      []string `json:",optional"`
}
```

Create `apps/api/internal/authruntime/config.go`:

```go
package authruntime

import "fmt"

type Config struct {
    Enabled            bool
    AllowedDomain      string
    SessionCookieName  string
    SessionTTLHours    int
    CookieSecure       bool
    RedirectURL        string
    AppRedirectURL     string
    GoogleClientID     string
    GoogleClientSecret string
    GoogleScopes       []string
}

func (c Config) Validate() error {
    if c.AllowedDomain == "" {
        return fmt.Errorf("allowed domain is required")
    }
    if c.SessionCookieName == "" {
        return fmt.Errorf("session cookie name is required")
    }
    if c.SessionTTLHours <= 0 {
        return fmt.Errorf("session ttl hours must be positive")
    }
    if !c.Enabled {
        return nil
    }
    if c.RedirectURL == "" || c.AppRedirectURL == "" || c.GoogleClientID == "" || c.GoogleClientSecret == "" {
        return fmt.Errorf("enabled oidc auth requires redirect url, app redirect url, client id, and client secret")
    }
    return nil
}
```

- [ ] **Step 4: Update YAML defaults**

Modify `apps/api/etc/configcenter.yaml`:

```yaml
Auth:
  Enabled: false
  AllowedDomain: clare.ai
  SessionCookieName: cc_session
  SessionTTLHours: 24
  CookieSecure: true
  RedirectURL: ""
  AppRedirectURL: ""
  GoogleClientID: ""
  GoogleClientSecret: ""
  GoogleScopes:
    - openid
    - email
    - profile
```

- [ ] **Step 5: Run config tests**

Run:

```bash
cd apps/api
go test ./internal/authruntime -run TestConfigValidate -count=1
```

Expected: pass.

- [ ] **Step 6: Commit config runtime**

Run:

```bash
git add apps/api/internal/config/config.go apps/api/etc/configcenter.yaml apps/api/internal/authruntime/config.go apps/api/internal/authruntime/config_test.go apps/api/go.mod apps/api/go.sum
git commit -m "feat: add auth runtime configuration"
```

Expected: commit includes only auth config and dependency files.

## Task 3: Cookie And Token Primitives

**Files:**

- Create: `apps/api/internal/authruntime/cookies.go`
- Create: `apps/api/internal/authruntime/cookies_test.go`
- Create: `apps/api/internal/authruntime/csrf.go`
- Create: `apps/api/internal/authruntime/csrf_test.go`

- [ ] **Step 1: Write cookie and hash tests**

Create tests proving:

- `GenerateOpaqueToken()` returns non-empty different values.
- `HashToken(token)` is deterministic and does not equal the original token.
- `SessionCookie` sets `HttpOnly`, `Secure` according to config, `SameSite=Lax`, path `/`, and expiry.
- `ClearSessionCookie` expires the cookie.

Use `httptest.NewRecorder()` and inspect `http.Response.Cookies()`.

- [ ] **Step 2: Run cookie tests and verify failure**

Run:

```bash
cd apps/api
go test ./internal/authruntime -run 'TestGenerateOpaqueToken|TestSessionCookie|TestClearSessionCookie' -count=1
```

Expected: fail because cookie functions do not exist.

- [ ] **Step 3: Implement cookie primitives**

Create `apps/api/internal/authruntime/cookies.go` with:

```go
func GenerateOpaqueToken() (string, error)
func HashToken(token string) string
func SessionCookie(name string, token string, expiresAt time.Time, secure bool) *http.Cookie
func ClearSessionCookie(name string, secure bool) *http.Cookie
```

Use `crypto/rand`, 32 random bytes, `base64.RawURLEncoding`, SHA-256, and `http.SameSiteLaxMode`.

- [ ] **Step 4: Write CSRF tests**

Create tests proving:

- `DeriveCSRFToken(sessionToken, csrfSecretHash)` is deterministic.
- Changing either input changes the derived token.
- `VerifyCSRFToken` accepts only the expected token.

- [ ] **Step 5: Run CSRF tests and verify failure**

Run:

```bash
cd apps/api
go test ./internal/authruntime -run 'TestDeriveCSRFToken|TestVerifyCSRFToken' -count=1
```

Expected: fail because CSRF functions do not exist.

- [ ] **Step 6: Implement CSRF helpers**

Create `apps/api/internal/authruntime/csrf.go` with:

```go
func DeriveCSRFToken(sessionToken string, csrfSecretHash string) string
func VerifyCSRFToken(sessionToken string, csrfSecretHash string, provided string) bool
```

Use HMAC-SHA256 and constant-time comparison.

- [ ] **Step 7: Run primitive tests**

Run:

```bash
cd apps/api
go test ./internal/authruntime -run 'TestGenerateOpaqueToken|TestSessionCookie|TestClearSessionCookie|TestDeriveCSRFToken|TestVerifyCSRFToken' -count=1
```

Expected: pass.

- [ ] **Step 8: Commit cookie and CSRF primitives**

Run:

```bash
git add apps/api/internal/authruntime/cookies.go apps/api/internal/authruntime/cookies_test.go apps/api/internal/authruntime/csrf.go apps/api/internal/authruntime/csrf_test.go
git commit -m "feat: add session cookie and csrf primitives"
```

Expected: commit includes only cookie/CSRF runtime files.

## Task 4: Repository Query Support For Bootstrap

**Files:**

- Modify: `apps/api/queries/sessions.sql`
- Modify generated: `apps/api/internal/repository/db/*.go`
- Modify: `apps/api/internal/repository/interfaces.go`

- [ ] **Step 1: Add repository compile test**

Modify `apps/api/internal/repository/postgres_test.go` so `AuthSessionRepository` compile coverage includes:

```go
_ = repos.AuthSessions()
```

and add interface methods in the test through a fake compile assertion once the interface is updated.

- [ ] **Step 2: Add role assignment queries**

Append to `apps/api/queries/sessions.sql`:

```sql
-- name: ListActiveRoleAssignmentsByUser :many
SELECT *
FROM role_assignments
WHERE user_id = $1
  AND revoked_at IS NULL
ORDER BY granted_at ASC;
```

- [ ] **Step 3: Generate sqlc code**

Run:

```bash
cd apps/api
sqlc generate
```

Expected: generated querier includes `ListActiveRoleAssignmentsByUser`.

- [ ] **Step 4: Update repository interface**

Modify `apps/api/internal/repository/interfaces.go`:

```go
ListActiveRoleAssignmentsByUser(ctx context.Context, userID string) ([]db.RoleAssignment, error)
```

- [ ] **Step 5: Run repository tests**

Run:

```bash
cd apps/api
go test ./internal/repository ./internal/repository/db -count=1
```

Expected: pass.

- [ ] **Step 6: Commit repository bootstrap support**

Run:

```bash
git add apps/api/queries/sessions.sql apps/api/internal/repository/db apps/api/internal/repository/interfaces.go apps/api/internal/repository/postgres_test.go
git commit -m "feat: add auth bootstrap repository query"
```

Expected: commit includes query, generated db code, and repository interface update.

## Task 5: Session Runtime

**Files:**

- Create: `apps/api/internal/authruntime/session.go`
- Create: `apps/api/internal/authruntime/session_test.go`
- Create: `apps/api/internal/authruntime/fakes_test.go`

- [ ] **Step 1: Write session creation tests**

Create tests with a fake `repository.AuthSessionRepository` proving:

- `CreateSession` stores only hashed session and CSRF values.
- Returned cookie token is not equal to stored hash.
- Expiry is based on configured TTL.
- First login with no active role assignment creates a global `dev` role assignment.
- Existing active role assignment prevents duplicate default role creation.

- [ ] **Step 2: Run session tests and verify failure**

Run:

```bash
cd apps/api
go test ./internal/authruntime -run TestCreateSession -count=1
```

Expected: fail because session runtime does not exist.

- [ ] **Step 3: Implement session runtime**

Create `apps/api/internal/authruntime/session.go` with:

```go
type SessionManager struct {
    Config Config
    Repo repository.AuthSessionRepository
    Now func() time.Time
    NewID func(prefix string) string
}

type GoogleUser struct {
    Email string
    DisplayName string
    AvatarURL string
}

type CreatedSession struct {
    User db.User
    Token string
    ExpiresAt time.Time
}

func (m *SessionManager) BootstrapUserAndCreateSession(ctx context.Context, user GoogleUser, clientIP string, userAgent string) (CreatedSession, error)
func (m *SessionManager) LookupSession(ctx context.Context, token string) (db.GetActiveSessionByHashRow, error)
func (m *SessionManager) RevokeSession(ctx context.Context, token string) error
```

Use `identity.NormalizeEmail`, `identity.IsAllowedCompanyEmail`, repository `UpsertGoogleUser`, `ListActiveRoleAssignmentsByUser`, `CreateRoleAssignment`, and `CreateSession`.

- [ ] **Step 4: Run session tests**

Run:

```bash
cd apps/api
go test ./internal/authruntime -run TestCreateSession -count=1
```

Expected: pass.

- [ ] **Step 5: Commit session runtime**

Run:

```bash
git add apps/api/internal/authruntime/session.go apps/api/internal/authruntime/session_test.go apps/api/internal/authruntime/fakes_test.go
git commit -m "feat: add postgres-backed session runtime"
```

Expected: commit includes session runtime and fake repository tests.

## Task 6: OIDC Runtime Abstraction

**Files:**

- Create: `apps/api/internal/authruntime/oidc.go`
- Create: `apps/api/internal/authruntime/oidc_test.go`

- [ ] **Step 1: Write OIDC runtime tests**

Create tests proving:

- Start URL includes state and configured redirect URL.
- Callback rejects non-`@clare.ai` email.
- Callback maps verified claims to `GoogleUser`.

Use a fake provider interface; do not call Google.

- [ ] **Step 2: Run OIDC tests and verify failure**

Run:

```bash
cd apps/api
go test ./internal/authruntime -run TestOIDC -count=1
```

Expected: fail because OIDC runtime does not exist.

- [ ] **Step 3: Implement OIDC abstraction**

Create `apps/api/internal/authruntime/oidc.go` with:

```go
type OIDCProvider interface {
    AuthCodeURL(state string) string
    ExchangeAndVerify(ctx context.Context, code string) (GoogleUser, error)
}

type GoogleOIDCProvider struct {
    oauth2Config oauth2.Config
    verifier *oidc.IDTokenVerifier
}

func NewGoogleOIDCProvider(ctx context.Context, cfg Config) (*GoogleOIDCProvider, error)
func (p *GoogleOIDCProvider) AuthCodeURL(state string) string
func (p *GoogleOIDCProvider) ExchangeAndVerify(ctx context.Context, code string) (GoogleUser, error)
```

Keep domain enforcement in callback runtime after claims mapping.

- [ ] **Step 4: Run OIDC tests**

Run:

```bash
cd apps/api
go test ./internal/authruntime -run TestOIDC -count=1
```

Expected: pass.

- [ ] **Step 5: Commit OIDC abstraction**

Run:

```bash
git add apps/api/internal/authruntime/oidc.go apps/api/internal/authruntime/oidc_test.go
git commit -m "feat: add google oidc runtime abstraction"
```

Expected: commit includes only OIDC runtime files.

## Task 7: HTTP Auth Runtime

**Files:**

- Create: `apps/api/internal/authruntime/runtime.go`
- Create: `apps/api/internal/authruntime/runtime_test.go`
- Modify: `apps/api/internal/svc/servicecontext.go`

- [ ] **Step 1: Write HTTP runtime tests**

Create tests proving:

- `Start` sets an auth-state cookie and redirects to provider URL.
- `Callback` validates state, creates a session, sets session cookie, clears state cookie, and redirects to `AppRedirectURL`.
- Invalid domain returns an error and does not set a session cookie.
- `GetSession` returns a populated `types.SessionResponse`.
- `GetCSRF` returns a token for active sessions.
- `Logout` revokes the session and clears the cookie.

- [ ] **Step 2: Run HTTP runtime tests and verify failure**

Run:

```bash
cd apps/api
go test ./internal/authruntime -run 'TestRuntime' -count=1
```

Expected: fail because runtime orchestration does not exist.

- [ ] **Step 3: Implement runtime orchestration**

Create `apps/api/internal/authruntime/runtime.go` with:

```go
type Runtime struct {
    Config Config
    Provider OIDCProvider
    Sessions *SessionManager
}

func (r *Runtime) Start(w http.ResponseWriter, req *http.Request) error
func (r *Runtime) Callback(w http.ResponseWriter, req *http.Request) error
func (r *Runtime) GetSession(req *http.Request) (*types.SessionResponse, error)
func (r *Runtime) GetCSRF(req *http.Request) (*types.CsrfResponse, error)
func (r *Runtime) Logout(w http.ResponseWriter, req *http.Request) error
```

Use `policy.SummaryForRole` to fill permission summary fields.

- [ ] **Step 4: Wire runtime into service context**

Modify `apps/api/internal/svc/servicecontext.go`:

- Add `Auth *authruntime.Runtime`.
- Build it only when `Config.Auth.Enabled` is true and repositories are available.
- Leave it nil when auth is disabled so local scaffold tests can run without Google or PostgreSQL.

- [ ] **Step 5: Run runtime tests**

Run:

```bash
cd apps/api
go test ./internal/authruntime ./internal/svc -count=1
```

Expected: pass.

- [ ] **Step 6: Commit HTTP runtime**

Run:

```bash
git add apps/api/internal/authruntime/runtime.go apps/api/internal/authruntime/runtime_test.go apps/api/internal/svc/servicecontext.go
git commit -m "feat: add auth http runtime"
```

Expected: commit includes HTTP runtime and service context wiring.

## Task 8: Wire go-zero Auth Handlers And Logic

**Files:**

- Modify: `apps/api/internal/handler/auth/getcsrfhandler.go`
- Modify: `apps/api/internal/handler/auth/getsessionhandler.go`
- Modify: `apps/api/internal/handler/auth/googlecallbackhandler.go`
- Modify: `apps/api/internal/handler/auth/googlestarthandler.go`
- Modify: `apps/api/internal/handler/auth/logouthandler.go`
- Modify: `apps/api/internal/logic/auth/getcsrflogic.go`
- Modify: `apps/api/internal/logic/auth/getsessionlogic.go`
- Modify: `apps/api/internal/logic/auth/googlecallbacklogic.go`
- Modify: `apps/api/internal/logic/auth/googlestartlogic.go`
- Modify: `apps/api/internal/logic/auth/logoutlogic.go`

- [ ] **Step 1: Write handler/logic tests**

Add focused tests for auth logic methods using a fake `authruntime.Runtime` or disabled runtime:

- disabled auth returns deterministic `auth_not_configured` errors for start/callback/session/csrf/logout.
- enabled fake runtime delegates each method.

- [ ] **Step 2: Run logic tests and verify failure**

Run:

```bash
cd apps/api
go test ./internal/logic/auth -count=1
```

Expected: fail because logic does not delegate to runtime yet.

- [ ] **Step 3: Modify logic methods to accept HTTP primitives**

Change logic method signatures:

```go
func (l *GoogleStartLogic) GoogleStart(w http.ResponseWriter, r *http.Request) error
func (l *GoogleCallbackLogic) GoogleCallback(w http.ResponseWriter, r *http.Request) error
func (l *GetSessionLogic) GetSession(r *http.Request) (*types.SessionResponse, error)
func (l *GetCsrfLogic) GetCsrf(r *http.Request) (*types.CsrfResponse, error)
func (l *LogoutLogic) Logout(w http.ResponseWriter, r *http.Request) error
```

Each method should return a clear error when `l.svcCtx.Auth == nil`.

- [ ] **Step 4: Modify handlers to pass `w` and `r`**

Update auth handlers so:

- start/callback/logout call logic with `w, r` and do not write `httpx.Ok` after redirects/cookie operations.
- session/csrf pass `r` and use `httpx.OkJsonCtx` for returned response.

- [ ] **Step 5: Run auth logic tests**

Run:

```bash
cd apps/api
go test ./internal/logic/auth ./internal/handler/auth -count=1
```

Expected: pass.

- [ ] **Step 6: Commit handler wiring**

Run:

```bash
git add apps/api/internal/logic/auth apps/api/internal/handler/auth
git commit -m "feat: wire auth handlers to runtime"
```

Expected: commit includes only auth handler and logic files.

## Task 9: Full Verification

**Files:**

- All Module 04 files

- [ ] **Step 1: Format Go code**

Run:

```bash
cd apps/api
gofmt -w internal/authruntime internal/config internal/svc internal/logic/auth internal/handler/auth internal/repository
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

- [ ] **Step 4: Verify sqlc generated code remains stable**

Run:

```bash
cd apps/api
sqlc generate
git diff --exit-code -- internal/repository/db
```

Expected: no diff in generated sqlc code.

- [ ] **Step 5: Review worktree scope**

Run:

```bash
git status --short
```

Expected: Module 04 files are committed or intentionally staged. Pre-existing user docs/prototype/screenshot changes may remain unstaged and must not be included in Module 04 commits.

## Self-Review

Spec coverage:

- Google OIDC start/callback is covered by Tasks 6-8.
- Non-`@clare.ai` rejection is covered by OIDC/runtime tests.
- Local user bootstrap and no role/status overwrite are covered by Tasks 4-5.
- Opaque secure session cookie is covered by Task 3 and runtime tests.
- CSRF token issuance is covered by Task 3 and runtime tests.
- Session lookup response is covered by Task 7.
- Logout revocation and cookie clearing are covered by Task 7.

Placeholder scan:

- No task requires real Google network calls in tests.
- No task asks for broad "error handling" without exact behavior.
- CSRF enforcement middleware is explicitly out of scope; token issuance and verifier helpers are in scope.

Type consistency:

- Runtime uses existing `types.SessionResponse` and `types.CsrfResponse`.
- Runtime maps repository generated `db.User` and active session rows into API types.
- Cookie names and auth settings come from `config.AuthConf` and map into `authruntime.Config`.
