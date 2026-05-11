# Config Center Backend Module 06 Registry And Managed Source Read APIs Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Status:** Completed and merged to `main`.

**Feature commit:** `302ddb1 feat: implement registry managed source read apis`

**Merged commit:** `d09069d merge: config center backend module 06`

**Goal:** Implement authenticated service, environment, source, and fragment registry read APIs with masked managed-source read responses.

**Architecture:** Keep go-zero handlers thin and put registry orchestration in `internal/logic/registry`. Registry metadata comes from existing repository interfaces; source-native content is read through an adapter contract and in-memory test doubles only. Normal read APIs always return masked content for sensitive values and never expose secret plaintext.

**Tech Stack:** Go 1.24, go-zero 1.9.x, goctl 1.10.1, PostgreSQL/sqlc metadata repositories, pgx/v5, Go `testing`.

---

## Source Documents

- `docs/superpowers/plans/2026-04-29-config-center-backend-module-roadmap.md`
- `docs/superpowers/plans/2026-04-29-config-center-backend-module-05-users-roles-and-policy-apis.md`
- `docs/superpowers/plans/2026-04-29-config-center-backend-foundation.md`
- `docs/tech-design.md`
- `docs/superpowers/specs/2026-04-16-config-center-ui-entry-redesign-design.md`
- `apps/api/api/configcenter.api`

## Current Baseline

- Module 05 is merged locally to `main` at merge commit `b89189d`.
- `GET /api/v1/services` exists in the API contract but the logic is still a scaffold.
- Repository interfaces already expose service, environment, source, and fragment lookup methods.
- Auth/session runtime exposes `CurrentActor` and rejects suspended sessions.
- Policy evaluation already knows how to select the actor's scoped role from active role assignments.
- There is no `internal/adapter` package yet in the current tree; Module 06 must create contracts and test doubles but not real native adapters.

## Non-Goals

- Do not implement real Helm, Cloud Run, Secret Manager, Kubernetes, or NFS adapters.
- Do not implement request creation, approval, execution, restore, drift, or source-version mutation flows.
- Do not return secret plaintext from normal read APIs.
- Do not add frontend production code or modify prototype assets.
- Do not stage or revert existing PRD, UI, prototype, screenshot, or `.cursor` working-tree changes.

## File Structure

- Modify `apps/api/api/configcenter.api`: add registry path types and read response shapes.
- Regenerate `apps/api/internal/types/types.go` and `apps/api/internal/handler/routes.go`.
- Create generated-style handlers under `apps/api/internal/handler/registry`.
- Modify `apps/api/internal/logic/registry/listserviceslogic.go`.
- Create registry logic files:
  - `apps/api/internal/logic/registry/authz.go`
  - `apps/api/internal/logic/registry/mapping.go`
  - `apps/api/internal/logic/registry/getservicelogic.go`
  - `apps/api/internal/logic/registry/listenvironmentsslogic.go` if goctl names the generated logic with the route name spelling; otherwise use the generated file names.
  - `apps/api/internal/logic/registry/listenvironmentlogic.go`
  - `apps/api/internal/logic/registry/listenvironmentssourceslogic.go`
  - `apps/api/internal/logic/registry/getfragmentlogic.go`
- Create `apps/api/internal/adapter/contract.go`: source read interface and typed read result.
- Create `apps/api/internal/adapter/memory.go`: in-memory adapter registry/test double used by logic tests and future modules.
- Modify `apps/api/internal/svc/servicecontext.go`: add an adapter registry field initialized only when callers provide one in tests; production remains nil until Module 11 wires real adapters.
- Add tests:
  - `apps/api/internal/logic/registry/registrylogic_test.go`
  - `apps/api/internal/handler/registry/registryhandler_test.go`
  - `apps/api/internal/adapter/memory_test.go`

## API Contract Target

Add these response types to `apps/api/api/configcenter.api`:

```go
type EnvironmentSummary {
	Id              string `json:"id"`
	Name            string `json:"name"`
	Stage           string `json:"stage"`
	IsQaEnvironment bool   `json:"is_qa_environment"`
	Region          string `json:"region,optional"`
	Status          string `json:"status"`
	SourceCount     int64  `json:"source_count"`
}

type SourceSummary {
	Id               string `json:"id"`
	SourceType       string `json:"source_type"`
	DisplayName      string `json:"display_name"`
	NativeRef        string `json:"native_ref"`
	CurrentVersionId string `json:"current_version_id,optional"`
	Status           string `json:"status"`
	FragmentCount    int64  `json:"fragment_count"`
}

type FragmentSummary {
	Id                string   `json:"id"`
	FragmentKey       string   `json:"fragment_key"`
	DisplayName       string   `json:"display_name"`
	FragmentType      string   `json:"fragment_type"`
	Editable          bool     `json:"editable"`
	SensitivityPolicy string   `json:"sensitivity_policy"`
	Actions           []string `json:"actions"`
}

type ServiceResponse {
	Service      ServiceSummary       `json:"service"`
	Environments []EnvironmentSummary `json:"environments"`
}

type EnvironmentListResponse {
	Service      ServiceSummary       `json:"service"`
	Environments []EnvironmentSummary `json:"environments"`
}

type SourceListResponse {
	Service     ServiceSummary     `json:"service"`
	Environment EnvironmentSummary `json:"environment"`
	Sources     []SourceSummary    `json:"sources"`
}

type FragmentVersionInfo {
	SourceVersionId string `json:"source_version_id,optional"`
	NativeRevision  string `json:"native_revision"`
}

type FragmentContent {
	Format      string   `json:"format"`
	Rendered    string   `json:"rendered"`
	MaskedPaths []string `json:"masked_paths"`
	PlainPaths  []string `json:"plain_paths"`
}

type FragmentReadResponse {
	Service     ServiceSummary      `json:"service"`
	Environment EnvironmentSummary  `json:"environment"`
	Source      SourceSummary       `json:"source"`
	Fragment    FragmentSummary     `json:"fragment"`
	Version     FragmentVersionInfo  `json:"version"`
	Content     FragmentContent      `json:"content"`
	Actions     []string            `json:"actions"`
}

type ServicePath {
	ServiceName string `path:"serviceName"`
}

type EnvironmentPath {
	ServiceName     string `path:"serviceName"`
	EnvironmentName string `path:"environmentName"`
}

type FragmentPath {
	ServiceName     string `path:"serviceName"`
	EnvironmentName string `path:"environmentName"`
	SourceId        string `path:"sourceId"`
	FragmentId      string `path:"fragmentId"`
}
```

Add these registry routes:

```go
@server (
	group:  registry
	prefix: /api/v1
)
service configcenter {
	@handler ListServices
	get /services returns (ServiceListResponse)

	@handler GetService
	get /services/:serviceName (ServicePath) returns (ServiceResponse)

	@handler ListEnvironments
	get /services/:serviceName/environments (ServicePath) returns (EnvironmentListResponse)

	@handler ListEnvironmentSources
	get /services/:serviceName/environments/:environmentName/sources (EnvironmentPath) returns (SourceListResponse)

	@handler GetFragment
	get /services/:serviceName/environments/:environmentName/sources/:sourceId/fragments/:fragmentId (FragmentPath) returns (FragmentReadResponse)
}
```

`NativeRef` and `SensitivityPolicy` are JSON strings in API responses so clients can display source-native metadata without the generated go-zero type needing arbitrary maps. `Content.Rendered` is always already masked for normal reads.

## Adapter Contract Target

Create `apps/api/internal/adapter/contract.go`:

```go
package adapter

import "context"

type SourceRef struct {
	ID        string
	Type      string
	NativeRef map[string]any
}

type FragmentRef struct {
	ID       string
	Key      string
	Selector map[string]any
}

type ReadResult struct {
	NativeRevision string
	Format         string
	Rendered       string
	MaskedPaths    []string
	PlainPaths     []string
}

type Connector interface {
	Read(ctx context.Context, source SourceRef, fragment FragmentRef) (ReadResult, error)
}

type Registry struct {
	connectors map[string]Connector
}

func NewRegistry(connectors map[string]Connector) *Registry {
	copied := make(map[string]Connector, len(connectors))
	for sourceType, connector := range connectors {
		copied[sourceType] = connector
	}
	return &Registry{connectors: copied}
}

func (r *Registry) Read(ctx context.Context, source SourceRef, fragment FragmentRef) (ReadResult, error) {
	if r == nil {
		return ReadResult{}, ErrConnectorUnavailable
	}
	connector := r.connectors[source.Type]
	if connector == nil {
		return ReadResult{}, ErrConnectorUnavailable
	}
	return connector.Read(ctx, source, fragment)
}
```

Create `apps/api/internal/adapter/memory.go` for tests:

```go
package adapter

import (
	"context"
	"errors"
)

var ErrConnectorUnavailable = errors.New("connector unavailable")
var ErrReadResultNotFound = errors.New("read result not found")

type MemoryConnector struct {
	Results map[string]ReadResult
}

func (m *MemoryConnector) Read(ctx context.Context, source SourceRef, fragment FragmentRef) (ReadResult, error) {
	key := source.ID + "/" + fragment.ID
	if m == nil || m.Results == nil {
		return ReadResult{}, ErrReadResultNotFound
	}
	result, ok := m.Results[key]
	if !ok {
		return ReadResult{}, ErrReadResultNotFound
	}
	return result, nil
}
```

## Error Semantics

- Missing or expired session: `401 {"error":{"code":"unauthenticated","message":"authentication required"}}`.
- Suspended user session: `403 {"error":{"code":"user_suspended","message":"user is suspended"}}`.
- Actor lacks scope access to the requested service/environment: `403 {"error":{"code":"permission_denied","message":"permission denied"}}`.
- Unknown service, environment, source, or fragment: `404 {"error":{"code":"not_found","message":"not found"}}`.
- Missing adapter connector or missing adapter read result: `503 {"error":{"code":"source_unavailable","message":"source unavailable"}}`.
- Repository unavailable: `503 {"error":{"code":"service_unavailable","message":"service unavailable"}}`.

## Authorization Rules

- `GET /services` requires an active authenticated session but does not require service scope.
- `GET /services/:serviceName` includes only environments visible to the actor through global, service, or service-environment role assignments.
- Environment, source, and fragment lookups require scope access to that service/environment.
- Global assignments grant all registry read scopes.
- Service assignments grant all environments under that service.
- Service-environment assignments grant only the named environment.
- Normal reads can return masked values to any scoped actor; plaintext secret reveal remains a separate secret-view flow.

## Task 1: API Contract And Generated Transport

**Files:**
- Modify: `apps/api/api/configcenter.api`
- Regenerate: `apps/api/internal/types/types.go`
- Regenerate: `apps/api/internal/handler/routes.go`
- Create/Regenerate: `apps/api/internal/handler/registry/*.go`
- Create/Regenerate: `apps/api/internal/logic/registry/*.go`

- [ ] **Step 1: Confirm current registry contract is incomplete**

Run:

```bash
cd apps/api
rg -n "GetService|ListEnvironmentSources|FragmentReadResponse" api/configcenter.api internal/types internal/handler/registry internal/logic/registry
```

Expected: no matches for `GetService`, `ListEnvironmentSources`, or `FragmentReadResponse`.

- [ ] **Step 2: Add the API types and routes**

Edit `apps/api/api/configcenter.api` with the exact types and route group from "API Contract Target". Keep the existing auth, policy, request, secret-view, and users groups unchanged.

- [ ] **Step 3: Validate and regenerate go-zero files**

Run:

```bash
cd apps/api
goctl api validate --api api/configcenter.api
goctl api go --api api/configcenter.api --dir .
```

Expected: validation succeeds and registry handler/logic stubs are generated.

- [ ] **Step 4: Run compile check and observe registry stubs**

Run:

```bash
cd apps/api
go test ./internal/types ./internal/handler/registry ./internal/logic/registry
```

Expected: tests either pass with stubs or fail only because new logic imports are not implemented yet. Any generated code compile errors must be fixed before continuing.

## Task 2: Adapter Contract And In-Memory Test Double

**Files:**
- Create: `apps/api/internal/adapter/contract.go`
- Create: `apps/api/internal/adapter/memory.go`
- Create: `apps/api/internal/adapter/memory_test.go`
- Modify: `apps/api/internal/svc/servicecontext.go`

- [ ] **Step 1: Write the failing adapter tests**

Create `apps/api/internal/adapter/memory_test.go`:

```go
package adapter

import (
	"context"
	"errors"
	"testing"
)

func TestRegistryReadDelegatesBySourceType(t *testing.T) {
	registry := NewRegistry(map[string]Connector{
		"cloud_run_envs": &MemoryConnector{Results: map[string]ReadResult{
			"src-env/frag-envs": {
				NativeRevision: "rev-001",
				Format:         "env_table",
				Rendered:       "LOG_LEVEL=info",
				PlainPaths:     []string{"LOG_LEVEL"},
			},
		}},
	})

	got, err := registry.Read(context.Background(), SourceRef{ID: "src-env", Type: "cloud_run_envs"}, FragmentRef{ID: "frag-envs"})

	if err != nil {
		t.Fatalf("Read() error = %v", err)
	}
	if got.NativeRevision != "rev-001" || got.Rendered != "LOG_LEVEL=info" {
		t.Fatalf("Read() = %+v, want registered read result", got)
	}
}

func TestRegistryReadReturnsUnavailableForMissingConnector(t *testing.T) {
	registry := NewRegistry(map[string]Connector{})

	_, err := registry.Read(context.Background(), SourceRef{ID: "src-secret", Type: "kubernetes_secret"}, FragmentRef{ID: "frag-secret"})

	if !errors.Is(err, ErrConnectorUnavailable) {
		t.Fatalf("Read() error = %v, want %v", err, ErrConnectorUnavailable)
	}
}

func TestMemoryConnectorReturnsNotFoundForMissingResult(t *testing.T) {
	connector := &MemoryConnector{Results: map[string]ReadResult{}}

	_, err := connector.Read(context.Background(), SourceRef{ID: "src"}, FragmentRef{ID: "frag"})

	if !errors.Is(err, ErrReadResultNotFound) {
		t.Fatalf("Read() error = %v, want %v", err, ErrReadResultNotFound)
	}
}
```

- [ ] **Step 2: Run the adapter tests and verify red**

Run:

```bash
cd apps/api
go test ./internal/adapter
```

Expected: fail because package `internal/adapter` does not exist or missing symbols.

- [ ] **Step 3: Implement the adapter package**

Create `contract.go` and `memory.go` with the exact code from "Adapter Contract Target".

- [ ] **Step 4: Add adapter registry to `ServiceContext`**

Modify `apps/api/internal/svc/servicecontext.go`:

```go
type ServiceContext struct {
	Config        config.Config
	DBPool        *pgxpool.Pool
	Repositories  repository.Repositories
	Auth          *authruntime.Runtime
	SourceReaders *adapter.Registry
}
```

Add import:

```go
	"github.com/wati/config-center/apps/api/internal/adapter"
```

Do not initialize real connectors in `NewServiceContext`; production nil behavior should surface `source_unavailable` until Module 11.

- [ ] **Step 5: Verify green**

Run:

```bash
cd apps/api
go test ./internal/adapter ./internal/svc
```

Expected: pass.

## Task 3: Registry Logic Tests And Mapping Helpers

**Files:**
- Create: `apps/api/internal/logic/registry/registrylogic_test.go`
- Create: `apps/api/internal/logic/registry/authz.go`
- Create: `apps/api/internal/logic/registry/mapping.go`
- Modify: `apps/api/internal/logic/registry/listserviceslogic.go`

- [ ] **Step 1: Write failing service list and scope tests**

Create the first half of `apps/api/internal/logic/registry/registrylogic_test.go`:

```go
package registry

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/wati/config-center/apps/api/internal/authruntime"
	"github.com/wati/config-center/apps/api/internal/repository"
	"github.com/wati/config-center/apps/api/internal/repository/db"
	"github.com/wati/config-center/apps/api/internal/svc"
)

func TestListServicesRequiresAuthenticatedSession(t *testing.T) {
	logic := NewListServicesLogic(context.Background(), &svc.ServiceContext{})

	_, err := logic.ListServices(httptest.NewRequest(http.MethodGet, "/api/v1/services", nil))

	if !errors.Is(err, ErrAuthRuntimeUnavailable) {
		t.Fatalf("ListServices() error = %v, want %v", err, ErrAuthRuntimeUnavailable)
	}
}

func TestListServicesReturnsActiveServices(t *testing.T) {
	repo := &fakeRegistryRepository{services: []db.Service{
		testService("svc-a", "whatsapp_inbox"),
		testService("svc-b", "campaign-service"),
	}}
	logic := NewListServicesLogic(context.Background(), testServiceContext("dev", "active", repo, nil))

	got, err := logic.ListServices(authedRequest(http.MethodGet, "/api/v1/services"))

	if err != nil {
		t.Fatalf("ListServices() error = %v", err)
	}
	if len(got.Services) != 2 || got.Services[0].Name != "whatsapp_inbox" || got.Services[1].Name != "campaign-service" {
		t.Fatalf("ListServices() = %+v, want mapped services", got)
	}
}

func TestListEnvironmentSourcesDeniesUnscopedActor(t *testing.T) {
	repo := &fakeRegistryRepository{
		service:     testService("svc-001", "whatsapp_inbox"),
		environment: testEnvironment("env-prod", "svc-001", "mt-prod", "prod"),
	}
	userRepo := &fakeUserRepository{assignments: []db.RoleAssignment{{
		ID:        "ra-other",
		UserID:    "usr-actor",
		Role:      "dev",
		ScopeType: "service",
		ServiceName: pgtype.Text{
			String: "other-service",
			Valid:  true,
		},
	}}}
	logic := NewListEnvironmentSourcesLogic(context.Background(), testServiceContext("dev", "active", repo, userRepo))

	_, err := logic.ListEnvironmentSources(authedRequest(http.MethodGet, "/api/v1/services/whatsapp_inbox/environments/mt-prod/sources"), &types.EnvironmentPath{
		ServiceName:     "whatsapp_inbox",
		EnvironmentName: "mt-prod",
	})

	if !errors.Is(err, ErrPermissionDenied) {
		t.Fatalf("ListEnvironmentSources() error = %v, want %v", err, ErrPermissionDenied)
	}
}
```

Add the fake repository, session, and fixture helpers in the same test file. The `fakeRepositories` implementation should return only registry, auth session, and users repositories; every other repository method can return nil.

- [ ] **Step 2: Run the focused logic tests and verify red**

Run:

```bash
cd apps/api
go test ./internal/logic/registry -run 'TestListServices|TestListEnvironmentSourcesDeniesUnscopedActor' -count=1
```

Expected: fail because `ListServices` currently has no request parameter and registry auth helpers do not exist.

- [ ] **Step 3: Implement registry auth helpers**

Create `apps/api/internal/logic/registry/authz.go` with:

```go
package registry

import (
	"errors"
	"net/http"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/wati/config-center/apps/api/internal/authruntime"
	"github.com/wati/config-center/apps/api/internal/repository"
	"github.com/wati/config-center/apps/api/internal/repository/db"
	"github.com/wati/config-center/apps/api/internal/svc"
)

var (
	ErrPermissionDenied       = errors.New("permission denied")
	ErrUnauthenticated        = errors.New("unauthenticated")
	ErrNotFound               = errors.New("not found")
	ErrSourceUnavailable      = errors.New("source unavailable")
	ErrAuthRuntimeUnavailable = errors.New("auth runtime is unavailable")
	ErrRepositoryUnavailable  = errors.New("repository is unavailable")
)

func currentActor(svcCtx *svc.ServiceContext, req *http.Request) (authruntime.Actor, error) {
	if svcCtx == nil || svcCtx.Auth == nil {
		return authruntime.Actor{}, ErrAuthRuntimeUnavailable
	}
	actor, err := svcCtx.Auth.CurrentActor(req)
	if err != nil {
		return authruntime.Actor{}, mapSessionError(err)
	}
	return actor, nil
}

func mapSessionError(err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, authruntime.ErrUserSuspended) {
		return err
	}
	if errors.Is(err, pgx.ErrNoRows) || strings.Contains(err.Error(), "session cookie is required") {
		return ErrUnauthenticated
	}
	return err
}

func registryRepositories(svcCtx *svc.ServiceContext) (repository.RegistryRepository, repository.UserRepository, error) {
	if svcCtx == nil || svcCtx.Repositories == nil {
		return nil, nil, ErrRepositoryUnavailable
	}
	registry := svcCtx.Repositories.Registry()
	users := svcCtx.Repositories.Users()
	if registry == nil || users == nil {
		return nil, nil, ErrRepositoryUnavailable
	}
	return registry, users, nil
}

func mapRegistryError(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	return ErrRepositoryUnavailable
}

func hasScopeAccess(assignments []db.RoleAssignment, service db.Service, environment db.Environment) bool {
	for _, assignment := range assignments {
		switch assignment.ScopeType {
		case "global":
			return true
		case "service":
			if assignment.ServiceName.Valid && assignment.ServiceName.String == service.Name {
				return true
			}
		case "service_environment":
			if assignment.ServiceName.Valid && assignment.ServiceName.String == service.Name &&
				assignment.EnvironmentName.Valid && assignment.EnvironmentName.String == environment.Name {
				return true
			}
		}
	}
	return false
}
```

- [ ] **Step 4: Implement mapping helpers**

Create `apps/api/internal/logic/registry/mapping.go` with service, environment, source, fragment, JSON-string, and action mapping helpers. For `FragmentSummary.Actions`, return `["view_current","view_history"]` and append `manage_source` when `fragment.Editable` is true.

- [ ] **Step 5: Implement `ListServices`**

Change `ListServices` to accept `*http.Request`, resolve current actor, load active services from the registry repository, and return `types.ServiceListResponse`.

- [ ] **Step 6: Verify green**

Run:

```bash
cd apps/api
go test ./internal/logic/registry -run 'TestListServices|TestListEnvironmentSourcesDeniesUnscopedActor' -count=1
```

Expected: pass.

## Task 4: Service, Environment, And Source Read Logic

**Files:**
- Modify/Create: `apps/api/internal/logic/registry/getservicelogic.go`
- Modify/Create: `apps/api/internal/logic/registry/listenvironmentslogic.go`
- Modify/Create: `apps/api/internal/logic/registry/listenvironmentsourceslogic.go`
- Modify: `apps/api/internal/logic/registry/registrylogic_test.go`

- [ ] **Step 1: Add failing service/environment/source tests**

Append tests that assert:

```go
func TestGetServiceReturnsOnlyVisibleEnvironments(t *testing.T) {
	repo := &fakeRegistryRepository{
		service: testService("svc-001", "whatsapp_inbox"),
		environments: []db.Environment{
			testEnvironment("env-dev", "svc-001", "mt-dev", "dev"),
			testEnvironment("env-prod", "svc-001", "mt-prod", "prod"),
		},
		sourcesByEnvironment: map[string][]db.Source{
			"env-dev":  {testSource("src-dev", "svc-001", "env-dev", "cloud_run_envs")},
			"env-prod": {testSource("src-prod", "svc-001", "env-prod", "kubernetes_secret")},
		},
	}
	userRepo := &fakeUserRepository{assignments: []db.RoleAssignment{{
		UserID: "usr-actor", Role: "dev", ScopeType: "service_environment",
		ServiceName: pgtype.Text{String: "whatsapp_inbox", Valid: true},
		EnvironmentName: pgtype.Text{String: "mt-dev", Valid: true},
	}}}
	logic := NewGetServiceLogic(context.Background(), testServiceContext("dev", "active", repo, userRepo))

	got, err := logic.GetService(authedRequest(http.MethodGet, "/api/v1/services/whatsapp_inbox"), &types.ServicePath{ServiceName: "whatsapp_inbox"})

	if err != nil {
		t.Fatalf("GetService() error = %v", err)
	}
	if len(got.Environments) != 1 || got.Environments[0].Name != "mt-dev" || got.Environments[0].SourceCount != 1 {
		t.Fatalf("GetService() environments = %+v, want only scoped mt-dev with source count", got.Environments)
	}
}
```

Also add `TestListEnvironmentSourcesReturnsSourcesWithFragmentCounts` that expects source summaries with `FragmentCount` populated from `ListFragmentsBySource`.

- [ ] **Step 2: Run tests and verify red**

Run:

```bash
cd apps/api
go test ./internal/logic/registry -run 'TestGetService|TestListEnvironmentSourcesReturnsSourcesWithFragmentCounts' -count=1
```

Expected: fail because logic is still scaffolded.

- [ ] **Step 3: Implement service and environment logic**

Implement:

- `GetService(req *http.Request, path *types.ServicePath) (*types.ServiceResponse, error)`
- `ListEnvironments(req *http.Request, path *types.ServicePath) (*types.EnvironmentListResponse, error)`

Both functions must:

- authenticate the actor
- fetch service by name
- fetch active environments
- fetch actor assignments
- include only environments for which `hasScopeAccess` is true
- populate `SourceCount` by calling `ListActiveSourcesByScope`

- [ ] **Step 4: Implement source listing logic**

Implement:

```go
func (l *ListEnvironmentSourcesLogic) ListEnvironmentSources(r *http.Request, req *types.EnvironmentPath) (*types.SourceListResponse, error)
```

It must authenticate, resolve service and environment, check scope access, list active sources, and populate `FragmentCount` by calling `ListFragmentsBySource` per source.

- [ ] **Step 5: Verify green**

Run:

```bash
cd apps/api
go test ./internal/logic/registry -run 'TestGetService|TestListEnvironmentSourcesReturnsSourcesWithFragmentCounts|TestListEnvironmentSourcesDeniesUnscopedActor' -count=1
```

Expected: pass.

## Task 5: Fragment Read Logic With Masked Managed Source Shape

**Files:**
- Modify/Create: `apps/api/internal/logic/registry/getfragmentlogic.go`
- Modify: `apps/api/internal/logic/registry/registrylogic_test.go`

- [ ] **Step 1: Add failing fragment read tests**

Append:

```go
func TestGetFragmentReturnsMaskedContentAndActions(t *testing.T) {
	repo := &fakeRegistryRepository{
		service:     testService("svc-001", "whatsapp_inbox"),
		environment: testEnvironment("env-prod", "svc-001", "mt-prod", "prod"),
		source:      testSource("src-secret", "svc-001", "env-prod", "kubernetes_secret"),
		fragment:    testFragment("frag-secret", "src-secret", "envs_secret", "secret_table", true),
	}
	userRepo := &fakeUserRepository{assignments: []db.RoleAssignment{{
		UserID: "usr-actor", Role: "sre", ScopeType: "service",
		ServiceName: pgtype.Text{String: "whatsapp_inbox", Valid: true},
	}}}
	sourceReaders := adapter.NewRegistry(map[string]adapter.Connector{
		"kubernetes_secret": &adapter.MemoryConnector{Results: map[string]adapter.ReadResult{
			"src-secret/frag-secret": {
				NativeRevision: "rv-123",
				Format:         "secret_table",
				Rendered:       "DB_PASSWORD=********",
				MaskedPaths:    []string{"DB_PASSWORD"},
				PlainPaths:     []string{},
			},
		}},
	})
	logic := NewGetFragmentLogic(context.Background(), testServiceContextWithReaders("sre", "active", repo, userRepo, sourceReaders))

	got, err := logic.GetFragment(authedRequest(http.MethodGet, "/api/v1/services/whatsapp_inbox/environments/mt-prod/sources/src-secret/fragments/frag-secret"), &types.FragmentPath{
		ServiceName: "whatsapp_inbox", EnvironmentName: "mt-prod", SourceId: "src-secret", FragmentId: "frag-secret",
	})

	if err != nil {
		t.Fatalf("GetFragment() error = %v", err)
	}
	if got.Content.Rendered != "DB_PASSWORD=********" || len(got.Content.MaskedPaths) != 1 {
		t.Fatalf("GetFragment() content = %+v, want masked content", got.Content)
	}
	if got.Version.NativeRevision != "rv-123" || got.Source.Id != "src-secret" || got.Fragment.Id != "frag-secret" {
		t.Fatalf("GetFragment() response = %+v, want source, fragment, version", got)
	}
	if len(got.Actions) == 0 || got.Actions[0] != "view_current" {
		t.Fatalf("GetFragment() actions = %+v, want view actions", got.Actions)
	}
}

func TestGetFragmentRejectsSourceEnvironmentMismatch(t *testing.T) {
	repo := &fakeRegistryRepository{
		service:     testService("svc-001", "whatsapp_inbox"),
		environment: testEnvironment("env-prod", "svc-001", "mt-prod", "prod"),
		source:      testSource("src-other", "svc-001", "env-other", "cloud_run_envs"),
	}
	userRepo := &fakeUserRepository{assignments: []db.RoleAssignment{{UserID: "usr-actor", Role: "sre", ScopeType: "global"}}}
	logic := NewGetFragmentLogic(context.Background(), testServiceContext("sre", "active", repo, userRepo))

	_, err := logic.GetFragment(authedRequest(http.MethodGet, "/api/v1/services/whatsapp_inbox/environments/mt-prod/sources/src-other/fragments/frag"), &types.FragmentPath{
		ServiceName: "whatsapp_inbox", EnvironmentName: "mt-prod", SourceId: "src-other", FragmentId: "frag",
	})

	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("GetFragment() error = %v, want %v", err, ErrNotFound)
	}
}
```

- [ ] **Step 2: Run tests and verify red**

Run:

```bash
cd apps/api
go test ./internal/logic/registry -run 'TestGetFragment' -count=1
```

Expected: fail because fragment read logic and source reader wiring are missing.

- [ ] **Step 3: Implement `GetFragment`**

The logic must:

- authenticate current actor
- resolve service by `ServiceName`
- resolve environment by service ID and `EnvironmentName`
- verify actor scope access
- load source by `SourceId`
- return `ErrNotFound` if source service/environment does not match the path
- load fragment by `FragmentId`
- return `ErrNotFound` if fragment source does not match the source
- unmarshal source `NativeRef` and fragment `Selector` from JSON into maps
- call `l.svcCtx.SourceReaders.Read`
- map adapter unavailable or missing read result to `ErrSourceUnavailable`
- return `FragmentReadResponse` with `source`, `fragment`, `version`, `content`, and `actions`

- [ ] **Step 4: Verify green**

Run:

```bash
cd apps/api
go test ./internal/logic/registry -run 'TestGetFragment' -count=1
```

Expected: pass.

## Task 6: Registry Handler Error Mapping

**Files:**
- Create: `apps/api/internal/handler/registry/errors.go`
- Modify generated registry handlers under `apps/api/internal/handler/registry`
- Create: `apps/api/internal/handler/registry/registryhandler_test.go`

- [ ] **Step 1: Write failing handler tests**

Create tests covering:

- missing session on `ListServicesHandler` returns `401 unauthenticated`
- suspended session returns `403 user_suspended`
- unscoped environment source listing returns `403 permission_denied`
- missing adapter for fragment read returns `503 source_unavailable`
- successful list services returns `200`

Use the same auth-runtime fake pattern as `apps/api/internal/handler/users/usershandler_test.go`.

- [ ] **Step 2: Run handler tests and verify red**

Run:

```bash
cd apps/api
go test ./internal/handler/registry -count=1
```

Expected: fail because go-zero default error mapping is not stable for the new registry errors.

- [ ] **Step 3: Implement registry error writer**

Create `errors.go` that mirrors users handler style and maps:

```go
ErrUnauthenticated -> 401 unauthenticated
authruntime.ErrUserSuspended -> 403 user_suspended
ErrPermissionDenied -> 403 permission_denied
ErrNotFound -> 404 not_found
ErrSourceUnavailable -> 503 source_unavailable
ErrAuthRuntimeUnavailable -> 503 auth_unavailable
ErrRepositoryUnavailable -> 503 service_unavailable
```

- [ ] **Step 4: Update registry handlers**

Each handler should call the logic method with the `*http.Request` and parsed path request where applicable. On error, call `writeRegistryError` before falling back to `httpx.ErrorCtx`.

- [ ] **Step 5: Verify green**

Run:

```bash
cd apps/api
go test ./internal/handler/registry -count=1
```

Expected: pass.

## Task 7: Full Verification And Local Merge

**Files:**
- No source changes unless verification finds a defect.

- [ ] **Step 1: Run focused package tests**

Run:

```bash
cd apps/api
go test ./internal/adapter ./internal/logic/registry ./internal/handler/registry
```

Expected: pass.

- [ ] **Step 2: Run full API tests**

Run:

```bash
cd apps/api
go test ./...
```

Expected: pass.

- [ ] **Step 3: Inspect working tree before staging**

Run:

```bash
git status --short
```

Expected: Module 06 changes are visible alongside pre-existing user PRD/UI/prototype/screenshot changes. Stage only Module 06 backend and plan files.

- [ ] **Step 4: Commit Module 06**

Run:

```bash
git add docs/superpowers/plans/2026-04-29-config-center-backend-module-06-registry-and-managed-source-read-apis.md \
  apps/api/api/configcenter.api \
  apps/api/internal/types/types.go \
  apps/api/internal/handler/routes.go \
  apps/api/internal/handler/registry \
  apps/api/internal/logic/registry \
  apps/api/internal/adapter \
  apps/api/internal/svc/servicecontext.go
git commit -m "feat: implement registry managed source read apis"
```

Expected: commit succeeds without staging unrelated docs/prototype/screenshot changes.

- [ ] **Step 5: Merge back to main locally**

Run:

```bash
git switch main
git merge --no-ff codex/config-center-backend-module-06 -m "merge: config center backend module 06"
```

Expected: Module 06 merge commit exists on local `main`. Do not push.

## Self-Review

- Spec coverage: Module 06 exit criteria map to tasks 3 through 6: active service listing, session/scope-protected environment/source lookups, fragment read response shape, masked-only normal reads, and adapter contracts.
- Placeholder scan: no `TBD`, `TODO`, or unspecified implementation steps are required to complete the module.
- Type consistency: API response names, logic method names, and adapter types are used consistently across tasks. If goctl generates slightly different file names, use the generated names while preserving route handler and method names.
