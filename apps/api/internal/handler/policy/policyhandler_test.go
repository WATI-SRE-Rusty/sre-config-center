package policy

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/wati/config-center/apps/api/internal/authruntime"
	"github.com/wati/config-center/apps/api/internal/repository"
	"github.com/wati/config-center/apps/api/internal/repository/db"
	"github.com/wati/config-center/apps/api/internal/svc"
)

func TestEvaluatePolicyHandlerReturns401ForMissingSession(t *testing.T) {
	handler := EvaluatePolicyHandler(testPolicyHandlerServiceContext(policyHandlerTestContext{
		role: "sre",
	}))
	req := httptest.NewRequest(http.MethodPost, "/api/v1/policy/evaluate", strings.NewReader(`{"action":"restore","service":"whatsapp_inbox","environment":"prod"}`))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	handler(rec, req)

	assertPolicyError(t, rec, http.StatusUnauthorized, "unauthenticated", "authentication required")
}

func TestEvaluatePolicyHandlerReturns403ForSuspendedUser(t *testing.T) {
	handler := EvaluatePolicyHandler(testPolicyHandlerServiceContext(policyHandlerTestContext{
		role:   "sre",
		status: "suspended",
	}))
	req := authedPolicyHandlerRequest(`{"action":"restore","service":"whatsapp_inbox","environment":"prod"}`)
	rec := httptest.NewRecorder()

	handler(rec, req)

	assertPolicyError(t, rec, http.StatusForbidden, "user_suspended", "user is suspended")
}

func TestEvaluatePolicyHandlerReturns404ForMissingEnvironment(t *testing.T) {
	handler := EvaluatePolicyHandler(testPolicyHandlerServiceContext(policyHandlerTestContext{
		role: "sre",
		registry: &fakePolicyHandlerRegistryRepository{
			service:        db.Service{ID: "svc-001", Name: "whatsapp_inbox"},
			environmentErr: pgx.ErrNoRows,
		},
		users: &fakePolicyHandlerUserRepository{roles: []db.RoleAssignment{
			{ID: "ra-global", UserID: "usr-actor", Role: "sre", ScopeType: "global"},
		}},
	}))
	req := authedPolicyHandlerRequest(`{"action":"restore","service":"whatsapp_inbox","environment":"missing"}`)
	rec := httptest.NewRecorder()

	handler(rec, req)

	assertPolicyError(t, rec, http.StatusNotFound, "not_found", "not found")
}

func TestEvaluatePolicyHandlerReturns400ForInvalidRequest(t *testing.T) {
	handler := EvaluatePolicyHandler(testPolicyHandlerServiceContext(policyHandlerTestContext{
		role: "sre",
	}))
	req := authedPolicyHandlerRequest(`{"action":`)
	rec := httptest.NewRecorder()

	handler(rec, req)

	assertPolicyError(t, rec, http.StatusBadRequest, "invalid_request", "invalid request")
}

type policyHandlerTestContext struct {
	role     string
	status   string
	registry repository.RegistryRepository
	users    repository.UserRepository
}

func testPolicyHandlerServiceContext(ctx policyHandlerTestContext) *svc.ServiceContext {
	status := ctx.status
	if status == "" {
		status = "active"
	}
	authRepo := &fakePolicyHandlerAuthSessionRepository{activeSession: db.GetActiveSessionByHashRow{
		ID:             "ses-001",
		UserID:         "usr-actor",
		CsrfSecretHash: "csrf-secret-hash",
		ExpiresAt:      pgtype.Timestamptz{Time: time.Date(2026, 5, 12, 10, 0, 0, 0, time.UTC), Valid: true},
		Email:          "actor@example.test",
		DisplayName:    "Actor User",
		Role:           ctx.role,
		Status:         status,
	}}
	return &svc.ServiceContext{
		Repositories: fakePolicyHandlerRepositories{
			auth:     authRepo,
			registry: ctx.registry,
			users:    ctx.users,
		},
		Auth: &authruntime.Runtime{
			Config: authruntime.Config{
				Enabled:           true,
				SessionCookieName: "cc_session",
				SessionTTLHours:   24,
			},
			Sessions: &authruntime.SessionManager{
				Config: authruntime.Config{SessionCookieName: "cc_session", SessionTTLHours: 24},
				Repo:   authRepo,
			},
		},
	}
}

func authedPolicyHandlerRequest(body string) *http.Request {
	req := httptest.NewRequest(http.MethodPost, "/api/v1/policy/evaluate", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.AddCookie(&http.Cookie{Name: "cc_session", Value: "raw-session-token"})
	return req
}

type fakePolicyHandlerRepositories struct {
	auth     repository.AuthSessionRepository
	registry repository.RegistryRepository
	users    repository.UserRepository
}

func (f fakePolicyHandlerRepositories) AuthSessions() repository.AuthSessionRepository { return f.auth }
func (f fakePolicyHandlerRepositories) Registry() repository.RegistryRepository        { return f.registry }
func (f fakePolicyHandlerRepositories) Requests() repository.RequestRepository         { return nil }
func (f fakePolicyHandlerRepositories) SecretViews() repository.SecretViewRepository   { return nil }
func (f fakePolicyHandlerRepositories) Audit() repository.AuditRepository              { return nil }
func (f fakePolicyHandlerRepositories) Versions() repository.VersionRepository         { return nil }
func (f fakePolicyHandlerRepositories) RestoreJobs() repository.RestoreRepository      { return nil }
func (f fakePolicyHandlerRepositories) Users() repository.UserRepository               { return f.users }

type fakePolicyHandlerAuthSessionRepository struct {
	activeSession db.GetActiveSessionByHashRow
}

var _ repository.AuthSessionRepository = (*fakePolicyHandlerAuthSessionRepository)(nil)

func (f *fakePolicyHandlerAuthSessionRepository) GetUserByEmail(context.Context, string) (db.User, error) {
	return db.User{}, nil
}

func (f *fakePolicyHandlerAuthSessionRepository) UpsertGoogleUser(context.Context, db.UpsertGoogleUserParams) (db.User, error) {
	return db.User{}, nil
}

func (f *fakePolicyHandlerAuthSessionRepository) CreateRoleAssignment(context.Context, db.CreateRoleAssignmentParams) (db.RoleAssignment, error) {
	return db.RoleAssignment{}, nil
}

func (f *fakePolicyHandlerAuthSessionRepository) ListActiveRoleAssignmentsByUser(context.Context, string) ([]db.RoleAssignment, error) {
	return nil, nil
}

func (f *fakePolicyHandlerAuthSessionRepository) CreateSession(context.Context, db.CreateSessionParams) (db.Session, error) {
	return db.Session{}, nil
}

func (f *fakePolicyHandlerAuthSessionRepository) GetActiveSessionByHash(context.Context, db.GetActiveSessionByHashParams) (db.GetActiveSessionByHashRow, error) {
	if f.activeSession.ID == "" {
		return db.GetActiveSessionByHashRow{}, pgx.ErrNoRows
	}
	return f.activeSession, nil
}

func (f *fakePolicyHandlerAuthSessionRepository) TouchSessionLastSeen(context.Context, db.TouchSessionLastSeenParams) error {
	return nil
}

func (f *fakePolicyHandlerAuthSessionRepository) RevokeSessionByHash(context.Context, db.RevokeSessionByHashParams) error {
	return nil
}

type fakePolicyHandlerRegistryRepository struct {
	service        db.Service
	serviceErr     error
	environment    db.Environment
	environmentErr error
}

var _ repository.RegistryRepository = (*fakePolicyHandlerRegistryRepository)(nil)

func (f *fakePolicyHandlerRegistryRepository) ListActiveServices(context.Context) ([]db.Service, error) {
	return nil, nil
}

func (f *fakePolicyHandlerRegistryRepository) GetActiveServiceByName(context.Context, string) (db.Service, error) {
	if f.serviceErr != nil {
		return db.Service{}, f.serviceErr
	}
	if f.service.ID == "" {
		return db.Service{}, pgx.ErrNoRows
	}
	return f.service, nil
}

func (f *fakePolicyHandlerRegistryRepository) ListActiveEnvironmentsByService(context.Context, string) ([]db.Environment, error) {
	return nil, nil
}

func (f *fakePolicyHandlerRegistryRepository) GetActiveEnvironmentByName(context.Context, db.GetActiveEnvironmentByNameParams) (db.Environment, error) {
	if f.environmentErr != nil {
		return db.Environment{}, f.environmentErr
	}
	if f.environment.ID == "" {
		return db.Environment{}, pgx.ErrNoRows
	}
	return f.environment, nil
}

func (f *fakePolicyHandlerRegistryRepository) ListActiveSourcesByScope(context.Context, db.ListActiveSourcesByScopeParams) ([]db.Source, error) {
	return nil, nil
}

func (f *fakePolicyHandlerRegistryRepository) GetActiveSourceByID(context.Context, string) (db.Source, error) {
	return db.Source{}, nil
}

func (f *fakePolicyHandlerRegistryRepository) ListFragmentsBySource(context.Context, string) ([]db.Fragment, error) {
	return nil, nil
}

func (f *fakePolicyHandlerRegistryRepository) GetFragmentByID(context.Context, string) (db.Fragment, error) {
	return db.Fragment{}, nil
}

type fakePolicyHandlerUserRepository struct {
	roles []db.RoleAssignment
}

var _ repository.UserRepository = (*fakePolicyHandlerUserRepository)(nil)

func (f *fakePolicyHandlerUserRepository) ListUsers(context.Context) ([]db.User, error) {
	return nil, nil
}

func (f *fakePolicyHandlerUserRepository) GetUserByID(context.Context, string) (db.User, error) {
	return db.User{}, nil
}

func (f *fakePolicyHandlerUserRepository) UpdateUserProfileAndStatus(context.Context, db.UpdateUserProfileAndStatusParams) (db.User, error) {
	return db.User{}, nil
}

func (f *fakePolicyHandlerUserRepository) UpdateUserProfileAndStatusWithAudit(context.Context, repository.UpdateUserProfileAndStatusWithAuditParams) (db.User, error) {
	return db.User{}, nil
}

func (f *fakePolicyHandlerUserRepository) ListActiveRoleAssignmentsForUser(context.Context, string) ([]db.RoleAssignment, error) {
	return f.roles, nil
}

func (f *fakePolicyHandlerUserRepository) RevokeActiveRoleAssignmentsForUser(context.Context, db.RevokeActiveRoleAssignmentsForUserParams) error {
	return nil
}

func (f *fakePolicyHandlerUserRepository) CreateRoleAssignment(context.Context, db.CreateRoleAssignmentParams) (db.RoleAssignment, error) {
	return db.RoleAssignment{}, nil
}

func (f *fakePolicyHandlerUserRepository) ReplaceUserRoleAssignments(context.Context, repository.ReplaceUserRoleAssignmentsParams) ([]db.RoleAssignment, error) {
	return nil, nil
}

func assertPolicyError(t *testing.T, rec *httptest.ResponseRecorder, status int, code string, message string) {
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
		t.Fatalf("error response = %+v, want code %q message %q", body.Error, code, message)
	}
}
