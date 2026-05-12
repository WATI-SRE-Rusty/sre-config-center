package registry

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/wati/config-center/apps/api/internal/authruntime"
	"github.com/wati/config-center/apps/api/internal/repository"
	"github.com/wati/config-center/apps/api/internal/repository/db"
	"github.com/wati/config-center/apps/api/internal/svc"
)

func TestListServicesHandlerReturns401ForMissingSession(t *testing.T) {
	handler := ListServicesHandler(testServiceContext("dev", "active", &fakeRegistryRepository{}))
	rec := httptest.NewRecorder()

	handler(rec, httptest.NewRequest(http.MethodGet, "/api/v1/services", nil))

	assertRegistryError(t, rec, http.StatusUnauthorized, "unauthenticated", "authentication required")
}

func TestListServicesHandlerPreservesSuccessBehavior(t *testing.T) {
	handler := ListServicesHandler(testServiceContext("dev", "active", &fakeRegistryRepository{services: []db.Service{{
		ID:             "svc-001",
		Name:           "whatsapp_inbox",
		OwnerTeam:      "sre",
		DeploymentType: "cloud_run",
		Status:         "active",
	}}}))
	req := httptest.NewRequest(http.MethodGet, "/api/v1/services", nil)
	req.AddCookie(&http.Cookie{Name: "cc_session", Value: "test-token"})
	rec := httptest.NewRecorder()

	handler(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body = %q", rec.Code, http.StatusOK, rec.Body.String())
	}
	var body struct {
		Services []struct {
			Id   string `json:"id"`
			Name string `json:"name"`
		} `json:"services"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode success response: %v; body = %q", err, rec.Body.String())
	}
	if len(body.Services) != 1 || body.Services[0].Name != "whatsapp_inbox" {
		t.Fatalf("success response = %+v, want one service", body)
	}
}

func assertRegistryError(t *testing.T, rec *httptest.ResponseRecorder, status int, code string, message string) {
	t.Helper()
	if rec.Code != status {
		t.Fatalf("status = %d, want %d; body = %q", rec.Code, status, rec.Body.String())
	}
	var body struct {
		Error struct {
			Code    string `json:"code"`
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode error response: %v; body = %q", err, rec.Body.String())
	}
	if body.Error.Code != code || body.Error.Message != message {
		t.Fatalf("error = %+v, want code %q message %q", body.Error, code, message)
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
	return f.activeSession, nil
}
func (f *fakeAuthSessionRepository) TouchSessionLastSeen(context.Context, db.TouchSessionLastSeenParams) error {
	return nil
}
func (f *fakeAuthSessionRepository) RevokeSessionByHash(context.Context, db.RevokeSessionByHashParams) error {
	return nil
}

type fakeRegistryRepository struct {
	services []db.Service
}

var _ repository.RegistryRepository = (*fakeRegistryRepository)(nil)

func (f *fakeRegistryRepository) ListActiveServices(context.Context) ([]db.Service, error) {
	return f.services, nil
}
func (f *fakeRegistryRepository) GetActiveServiceByName(context.Context, string) (db.Service, error) {
	return db.Service{}, nil
}
func (f *fakeRegistryRepository) ListActiveEnvironmentsByService(context.Context, string) ([]db.Environment, error) {
	return nil, nil
}
func (f *fakeRegistryRepository) GetActiveEnvironmentByName(context.Context, db.GetActiveEnvironmentByNameParams) (db.Environment, error) {
	return db.Environment{}, nil
}
func (f *fakeRegistryRepository) ListActiveSourcesByScope(context.Context, db.ListActiveSourcesByScopeParams) ([]db.Source, error) {
	return nil, nil
}
func (f *fakeRegistryRepository) GetActiveSourceByID(context.Context, string) (db.Source, error) {
	return db.Source{}, nil
}
func (f *fakeRegistryRepository) ListFragmentsBySource(context.Context, string) ([]db.Fragment, error) {
	return nil, nil
}
func (f *fakeRegistryRepository) GetFragmentByID(context.Context, string) (db.Fragment, error) {
	return db.Fragment{}, nil
}

type fakeUserRepository struct{}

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
	return nil, nil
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

func testServiceContext(role string, status string, registryRepo repository.RegistryRepository) *svc.ServiceContext {
	authRepo := &fakeAuthSessionRepository{activeSession: db.GetActiveSessionByHashRow{
		ID:             "ses-001",
		UserID:         "usr-actor",
		Email:          "actor@example.test",
		DisplayName:    "Actor",
		Role:           role,
		Status:         status,
		SessionHash:    authruntime.HashToken("test-token"),
		CsrfSecretHash: authruntime.HashToken("csrf-secret"),
		ExpiresAt:      pgtype.Timestamptz{Time: time.Now().Add(time.Hour), Valid: true},
	}}
	return &svc.ServiceContext{
		Repositories: fakeRepositories{auth: authRepo, registry: registryRepo, users: &fakeUserRepository{}},
		Auth: &authruntime.Runtime{
			Config: authruntime.Config{Enabled: true, SessionCookieName: "cc_session", SessionTTLHours: 24},
			Sessions: &authruntime.SessionManager{
				Config: authruntime.Config{SessionCookieName: "cc_session", SessionTTLHours: 24},
				Repo:   authRepo,
			},
		},
	}
}
