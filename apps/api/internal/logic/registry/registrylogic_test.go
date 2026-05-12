package registry

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/wati/config-center/apps/api/internal/adapter"
	"github.com/wati/config-center/apps/api/internal/authruntime"
	"github.com/wati/config-center/apps/api/internal/repository"
	"github.com/wati/config-center/apps/api/internal/repository/db"
	"github.com/wati/config-center/apps/api/internal/svc"
	"github.com/wati/config-center/apps/api/internal/types"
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
	logic := NewListServicesLogic(context.Background(), testServiceContext("dev", "active", repo, &fakeUserRepository{}))

	got, err := logic.ListServices(authedRequest(http.MethodGet, "/api/v1/services"))

	if err != nil {
		t.Fatalf("ListServices() error = %v", err)
	}
	if len(got.Services) != 2 || got.Services[0].Name != "whatsapp_inbox" || got.Services[1].Name != "campaign-service" {
		t.Fatalf("ListServices() = %+v, want mapped services", got)
	}
}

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
		UserID:          "usr-actor",
		Role:            "dev",
		ScopeType:       "service_environment",
		ServiceName:     pgtype.Text{String: "whatsapp_inbox", Valid: true},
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

func TestListEnvironmentSourcesDeniesUnscopedActor(t *testing.T) {
	repo := &fakeRegistryRepository{
		service:     testService("svc-001", "whatsapp_inbox"),
		environment: testEnvironment("env-prod", "svc-001", "mt-prod", "prod"),
	}
	userRepo := &fakeUserRepository{assignments: []db.RoleAssignment{{
		UserID:      "usr-actor",
		Role:        "dev",
		ScopeType:   "service",
		ServiceName: pgtype.Text{String: "other-service", Valid: true},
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

func TestListEnvironmentSourcesReturnsSourcesWithFragmentCounts(t *testing.T) {
	repo := &fakeRegistryRepository{
		service:     testService("svc-001", "whatsapp_inbox"),
		environment: testEnvironment("env-dev", "svc-001", "mt-dev", "dev"),
		sourcesByEnvironment: map[string][]db.Source{
			"env-dev": {
				testSource("src-env", "svc-001", "env-dev", "cloud_run_envs"),
				testSource("src-secret", "svc-001", "env-dev", "cloud_run_envs_secret"),
			},
		},
		fragmentsBySource: map[string][]db.Fragment{
			"src-env":    {testFragment("frag-envs", "src-env", "envs", "env_table", true)},
			"src-secret": {testFragment("frag-secret-1", "src-secret", "secret-a", "secret_table", true), testFragment("frag-secret-2", "src-secret", "secret-b", "secret_table", false)},
		},
	}
	userRepo := &fakeUserRepository{assignments: []db.RoleAssignment{{UserID: "usr-actor", Role: "sre", ScopeType: "global"}}}
	logic := NewListEnvironmentSourcesLogic(context.Background(), testServiceContext("sre", "active", repo, userRepo))

	got, err := logic.ListEnvironmentSources(authedRequest(http.MethodGet, "/api/v1/services/whatsapp_inbox/environments/mt-dev/sources"), &types.EnvironmentPath{
		ServiceName:     "whatsapp_inbox",
		EnvironmentName: "mt-dev",
	})

	if err != nil {
		t.Fatalf("ListEnvironmentSources() error = %v", err)
	}
	if len(got.Sources) != 2 || got.Sources[0].FragmentCount != 1 || got.Sources[1].FragmentCount != 2 {
		t.Fatalf("ListEnvironmentSources() sources = %+v, want fragment counts", got.Sources)
	}
}

func TestGetFragmentReturnsMaskedContentAndActions(t *testing.T) {
	repo := &fakeRegistryRepository{
		service:     testService("svc-001", "whatsapp_inbox"),
		environment: testEnvironment("env-prod", "svc-001", "mt-prod", "prod"),
		source:      testSource("src-secret", "svc-001", "env-prod", "kubernetes_secret"),
		fragment:    testFragment("frag-secret", "src-secret", "envs_secret", "secret_table", true),
	}
	userRepo := &fakeUserRepository{assignments: []db.RoleAssignment{{
		UserID:      "usr-actor",
		Role:        "sre",
		ScopeType:   "service",
		ServiceName: pgtype.Text{String: "whatsapp_inbox", Valid: true},
	}}}
	sourceReaders := adapter.NewRegistry(map[string]adapter.Connector{
		"kubernetes_secret": &adapter.MemoryConnector{Results: map[string]adapter.ReadResult{
			"src-secret/frag-secret": {
				NativeRevision: "rv-123",
				Format:         "secret_table",
				Rendered:       "DB_PASSWORD=********",
				MaskedPaths:    []string{"DB_PASSWORD"},
			},
		}},
	})
	logic := NewGetFragmentLogic(context.Background(), testServiceContextWithReaders("sre", "active", repo, userRepo, sourceReaders))

	got, err := logic.GetFragment(authedRequest(http.MethodGet, "/api/v1/services/whatsapp_inbox/environments/mt-prod/sources/src-secret/fragments/frag-secret"), &types.FragmentPath{
		ServiceName:     "whatsapp_inbox",
		EnvironmentName: "mt-prod",
		SourceId:        "src-secret",
		FragmentId:      "frag-secret",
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
		ServiceName:     "whatsapp_inbox",
		EnvironmentName: "mt-prod",
		SourceId:        "src-other",
		FragmentId:      "frag",
	})

	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("GetFragment() error = %v, want %v", err, ErrNotFound)
	}
}

type fakeRepositories struct {
	auth     repository.AuthSessionRepository
	registry repository.RegistryRepository
	users    repository.UserRepository
}

func (f fakeRepositories) AuthSessions() repository.AuthSessionRepository { return f.auth }
func (f fakeRepositories) Registry() repository.RegistryRepository        { return f.registry }
func (f fakeRepositories) Requests() repository.RequestRepository         { return nil }
func (f fakeRepositories) SecretViews() repository.SecretViewRepository   { return nil }
func (f fakeRepositories) Audit() repository.AuditRepository              { return nil }
func (f fakeRepositories) Versions() repository.VersionRepository         { return nil }
func (f fakeRepositories) RestoreJobs() repository.RestoreRepository      { return nil }
func (f fakeRepositories) Users() repository.UserRepository               { return f.users }

type fakeAuthSessionRepository struct {
	activeSession db.GetActiveSessionByHashRow
	err           error
}

var _ repository.AuthSessionRepository = (*fakeAuthSessionRepository)(nil)

func (f *fakeAuthSessionRepository) GetUserByEmail(context.Context, string) (db.User, error) {
	return db.User{}, nil
}
func (f *fakeAuthSessionRepository) UpsertGoogleUser(context.Context, db.UpsertGoogleUserParams) (db.User, error) {
	return db.User{}, nil
}
func (f *fakeAuthSessionRepository) CreateRoleAssignment(context.Context, db.CreateRoleAssignmentParams) (db.RoleAssignment, error) {
	return db.RoleAssignment{}, nil
}
func (f *fakeAuthSessionRepository) ListActiveRoleAssignmentsByUser(context.Context, string) ([]db.RoleAssignment, error) {
	return nil, nil
}
func (f *fakeAuthSessionRepository) CreateSession(context.Context, db.CreateSessionParams) (db.Session, error) {
	return db.Session{}, nil
}
func (f *fakeAuthSessionRepository) GetActiveSessionByHash(context.Context, db.GetActiveSessionByHashParams) (db.GetActiveSessionByHashRow, error) {
	if f.err != nil {
		return db.GetActiveSessionByHashRow{}, f.err
	}
	return f.activeSession, nil
}
func (f *fakeAuthSessionRepository) TouchSessionLastSeen(context.Context, db.TouchSessionLastSeenParams) error {
	return nil
}
func (f *fakeAuthSessionRepository) RevokeSessionByHash(context.Context, db.RevokeSessionByHashParams) error {
	return nil
}

type fakeRegistryRepository struct {
	services             []db.Service
	service              db.Service
	environment          db.Environment
	environments         []db.Environment
	source               db.Source
	fragment             db.Fragment
	sourcesByEnvironment map[string][]db.Source
	fragmentsBySource    map[string][]db.Fragment
}

var _ repository.RegistryRepository = (*fakeRegistryRepository)(nil)

func (f *fakeRegistryRepository) ListActiveServices(context.Context) ([]db.Service, error) {
	return f.services, nil
}
func (f *fakeRegistryRepository) GetActiveServiceByName(ctx context.Context, name string) (db.Service, error) {
	if f.service.ID != "" && f.service.Name == name {
		return f.service, nil
	}
	for _, service := range f.services {
		if service.Name == name {
			return service, nil
		}
	}
	return db.Service{}, pgx.ErrNoRows
}
func (f *fakeRegistryRepository) ListActiveEnvironmentsByService(ctx context.Context, serviceID string) ([]db.Environment, error) {
	return f.environments, nil
}
func (f *fakeRegistryRepository) GetActiveEnvironmentByName(ctx context.Context, arg db.GetActiveEnvironmentByNameParams) (db.Environment, error) {
	if f.environment.ID != "" && f.environment.ServiceID == arg.ServiceID && f.environment.Name == arg.Name {
		return f.environment, nil
	}
	for _, environment := range f.environments {
		if environment.ServiceID == arg.ServiceID && environment.Name == arg.Name {
			return environment, nil
		}
	}
	return db.Environment{}, pgx.ErrNoRows
}
func (f *fakeRegistryRepository) ListActiveSourcesByScope(ctx context.Context, arg db.ListActiveSourcesByScopeParams) ([]db.Source, error) {
	return f.sourcesByEnvironment[arg.EnvironmentID], nil
}
func (f *fakeRegistryRepository) GetActiveSourceByID(ctx context.Context, id string) (db.Source, error) {
	if f.source.ID == id {
		return f.source, nil
	}
	for _, sources := range f.sourcesByEnvironment {
		for _, source := range sources {
			if source.ID == id {
				return source, nil
			}
		}
	}
	return db.Source{}, pgx.ErrNoRows
}
func (f *fakeRegistryRepository) ListFragmentsBySource(ctx context.Context, sourceID string) ([]db.Fragment, error) {
	return f.fragmentsBySource[sourceID], nil
}
func (f *fakeRegistryRepository) GetFragmentByID(ctx context.Context, id string) (db.Fragment, error) {
	if f.fragment.ID == id {
		return f.fragment, nil
	}
	for _, fragments := range f.fragmentsBySource {
		for _, fragment := range fragments {
			if fragment.ID == id {
				return fragment, nil
			}
		}
	}
	return db.Fragment{}, pgx.ErrNoRows
}

type fakeUserRepository struct {
	assignments []db.RoleAssignment
}

var _ repository.UserRepository = (*fakeUserRepository)(nil)

func (f *fakeUserRepository) ListUsers(context.Context) ([]db.User, error) { return nil, nil }
func (f *fakeUserRepository) GetUserByID(context.Context, string) (db.User, error) {
	return db.User{}, nil
}
func (f *fakeUserRepository) UpdateUserProfileAndStatus(context.Context, db.UpdateUserProfileAndStatusParams) (db.User, error) {
	return db.User{}, nil
}
func (f *fakeUserRepository) UpdateUserProfileAndStatusWithAudit(context.Context, repository.UpdateUserProfileAndStatusWithAuditParams) (db.User, error) {
	return db.User{}, nil
}
func (f *fakeUserRepository) ListActiveRoleAssignmentsForUser(context.Context, string) ([]db.RoleAssignment, error) {
	return f.assignments, nil
}
func (f *fakeUserRepository) RevokeActiveRoleAssignmentsForUser(context.Context, db.RevokeActiveRoleAssignmentsForUserParams) error {
	return nil
}
func (f *fakeUserRepository) CreateRoleAssignment(context.Context, db.CreateRoleAssignmentParams) (db.RoleAssignment, error) {
	return db.RoleAssignment{}, nil
}
func (f *fakeUserRepository) ReplaceUserRoleAssignments(context.Context, repository.ReplaceUserRoleAssignmentsParams) ([]db.RoleAssignment, error) {
	return nil, nil
}

func testServiceContext(role string, status string, registryRepo repository.RegistryRepository, usersRepo repository.UserRepository) *svc.ServiceContext {
	return testServiceContextWithReaders(role, status, registryRepo, usersRepo, nil)
}

func testServiceContextWithReaders(role string, status string, registryRepo repository.RegistryRepository, usersRepo repository.UserRepository, sourceReaders *adapter.Registry) *svc.ServiceContext {
	authRepo := &fakeAuthSessionRepository{activeSession: activeSessionRow(role, status)}
	return &svc.ServiceContext{
		Repositories:  fakeRepositories{auth: authRepo, registry: registryRepo, users: usersRepo},
		Auth:          testRuntime(authRepo),
		SourceReaders: sourceReaders,
	}
}

func testRuntime(authRepo repository.AuthSessionRepository) *authruntime.Runtime {
	return &authruntime.Runtime{
		Config: authruntime.Config{Enabled: true, SessionCookieName: "cc_session", SessionTTLHours: 24},
		Sessions: &authruntime.SessionManager{
			Config: authruntime.Config{SessionCookieName: "cc_session", SessionTTLHours: 24},
			Repo:   authRepo,
		},
	}
}

func activeSessionRow(role string, status string) db.GetActiveSessionByHashRow {
	return db.GetActiveSessionByHashRow{
		ID:             "ses-001",
		UserID:         "usr-actor",
		Email:          "actor@example.test",
		DisplayName:    "Actor",
		Role:           role,
		Status:         status,
		SessionHash:    authruntime.HashToken("test-token"),
		CsrfSecretHash: authruntime.HashToken("csrf-secret"),
		ExpiresAt:      pgtype.Timestamptz{Time: time.Now().Add(time.Hour), Valid: true},
	}
}

func authedRequest(method string, target string) *http.Request {
	req := httptest.NewRequest(method, target, nil)
	req.AddCookie(&http.Cookie{Name: "cc_session", Value: "test-token"})
	return req
}

func testService(id string, name string) db.Service {
	return db.Service{ID: id, Name: name, OwnerTeam: "sre", DeploymentType: "cloud_run", Status: "active"}
}

func testEnvironment(id string, serviceID string, name string, stage string) db.Environment {
	return db.Environment{ID: id, ServiceID: serviceID, Name: name, Stage: stage, Status: "active"}
}

func testSource(id string, serviceID string, environmentID string, sourceType string) db.Source {
	return db.Source{
		ID:            id,
		ServiceID:     serviceID,
		EnvironmentID: environmentID,
		SourceType:    sourceType,
		DisplayName:   sourceType + " source",
		NativeRef:     []byte(`{"name":"native-ref"}`),
		Status:        "active",
	}
}

func testFragment(id string, sourceID string, key string, fragmentType string, editable bool) db.Fragment {
	return db.Fragment{
		ID:                id,
		SourceID:          sourceID,
		FragmentKey:       key,
		DisplayName:       key,
		FragmentType:      fragmentType,
		Selector:          []byte(`{"path":"env"}`),
		SensitivityPolicy: []byte(`{"mode":"masked"}`),
		Editable:          editable,
	}
}
