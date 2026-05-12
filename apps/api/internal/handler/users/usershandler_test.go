package users

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/wati/config-center/apps/api/internal/authruntime"
	"github.com/wati/config-center/apps/api/internal/repository"
	"github.com/wati/config-center/apps/api/internal/repository/db"
	"github.com/wati/config-center/apps/api/internal/svc"
	"github.com/zeromicro/go-zero/rest/pathvar"
)

func TestListUsersHandlerReturns401ForMissingSession(t *testing.T) {
	handler := ListUsersHandler(testServiceContext("admin", "active", &fakeUserRepository{users: []db.User{testUser("usr-001", "user@example.test", "dev")}}))
	rec := httptest.NewRecorder()

	handler(rec, httptest.NewRequest(http.MethodGet, "/api/v1/users", nil))

	assertUsersError(t, rec, http.StatusUnauthorized, "unauthenticated", "authentication required")
}

func TestListUsersHandlerReturns403ForSuspendedUser(t *testing.T) {
	handler := ListUsersHandler(testServiceContext("admin", "suspended", &fakeUserRepository{}))
	req := authedRequest(http.MethodGet, "/api/v1/users", "")
	rec := httptest.NewRecorder()

	handler(rec, req)

	assertUsersError(t, rec, http.StatusForbidden, "user_suspended", "user is suspended")
}

func TestListUsersHandlerReturns403ForPermissionDenied(t *testing.T) {
	handler := ListUsersHandler(testServiceContext("dev", "active", &fakeUserRepository{}))
	req := authedRequest(http.MethodGet, "/api/v1/users", "")
	rec := httptest.NewRecorder()

	handler(rec, req)

	assertUsersError(t, rec, http.StatusForbidden, "permission_denied", "permission denied")
}

func TestUsersHandlersMapPermissionDeniedAcrossAllHandlers(t *testing.T) {
	svcCtx := testServiceContext("dev", "active", &fakeUserRepository{})
	tests := []struct {
		name    string
		handler http.HandlerFunc
		request *http.Request
	}{
		{
			name:    "list",
			handler: ListUsersHandler(svcCtx),
			request: authedRequest(http.MethodGet, "/api/v1/users", ""),
		},
		{
			name:    "get user",
			handler: GetUserHandler(svcCtx),
			request: pathRequest(http.MethodGet, "/api/v1/users/usr-target", "", "usr-target"),
		},
		{
			name:    "get roles",
			handler: GetUserRolesHandler(svcCtx),
			request: pathRequest(http.MethodGet, "/api/v1/users/usr-target/roles", "", "usr-target"),
		},
		{
			name:    "update user",
			handler: UpdateUserHandler(svcCtx),
			request: pathRequest(http.MethodPatch, "/api/v1/users/usr-target", `{"status":"active"}`, "usr-target"),
		},
		{
			name:    "update roles",
			handler: UpdateUserRolesHandler(svcCtx),
			request: pathRequest(http.MethodPut, "/api/v1/users/usr-target/roles", `{"roles":[{"role":"dev","scope_type":"global"}],"reason":"test"}`, "usr-target"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := httptest.NewRecorder()

			tt.handler(rec, tt.request)

			assertUsersError(t, rec, http.StatusForbidden, "permission_denied", "permission denied")
		})
	}
}

func TestUpdateUserRolesHandlerReturns400ForInvalidRequest(t *testing.T) {
	handler := UpdateUserRolesHandler(testServiceContext("admin", "active", &fakeUserRepository{}))
	req := authedRequest(http.MethodPut, "/api/v1/users/usr-target/roles", `{"roles":[{"role":"dev","scope_type":"global","service_name":"api"}],"reason":"invalid"}`)
	req = pathvar.WithVars(req, map[string]string{"userId": "usr-target"})
	rec := httptest.NewRecorder()

	handler(rec, req)

	assertUsersError(t, rec, http.StatusBadRequest, "invalid_request", "invalid request")
}

func TestListUsersHandlerReturns503WhenAuthUnavailable(t *testing.T) {
	handler := ListUsersHandler(&svc.ServiceContext{})
	req := authedRequest(http.MethodGet, "/api/v1/users", "")
	rec := httptest.NewRecorder()

	handler(rec, req)

	assertUsersError(t, rec, http.StatusServiceUnavailable, "auth_unavailable", "auth service unavailable")
}

func TestListUsersHandlerReturns503WhenRepositoryUnavailable(t *testing.T) {
	handler := ListUsersHandler(&svc.ServiceContext{Auth: testRuntime("admin", "active")})
	req := authedRequest(http.MethodGet, "/api/v1/users", "")
	rec := httptest.NewRecorder()

	handler(rec, req)

	assertUsersError(t, rec, http.StatusServiceUnavailable, "service_unavailable", "service unavailable")
}

func TestListUsersHandlerPreservesSuccessBehavior(t *testing.T) {
	handler := ListUsersHandler(testServiceContext("admin", "active", &fakeUserRepository{users: []db.User{
		testUser("usr-001", "user@example.test", "dev"),
	}}))
	req := authedRequest(http.MethodGet, "/api/v1/users", "")
	rec := httptest.NewRecorder()

	handler(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body = %q", rec.Code, http.StatusOK, rec.Body.String())
	}
	var body struct {
		Users []struct {
			Id    string `json:"id"`
			Email string `json:"email"`
		} `json:"users"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode success response: %v; body = %q", err, rec.Body.String())
	}
	if len(body.Users) != 1 || body.Users[0].Id != "usr-001" {
		t.Fatalf("success response = %+v, want one mapped user", body)
	}
}

type fakeRepositories struct {
	auth  repository.AuthSessionRepository
	users repository.UserRepository
}

func (f fakeRepositories) AuthSessions() repository.AuthSessionRepository { return f.auth }
func (f fakeRepositories) Registry() repository.RegistryRepository        { return nil }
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

type fakeUserRepository struct {
	users []db.User
}

var _ repository.UserRepository = (*fakeUserRepository)(nil)

func (f *fakeUserRepository) ListUsers(context.Context) ([]db.User, error) {
	return f.users, nil
}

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

func testServiceContext(role string, status string, usersRepo repository.UserRepository) *svc.ServiceContext {
	authRepo := &fakeAuthSessionRepository{activeSession: activeSessionRow(role, status)}
	repos := fakeRepositories{auth: authRepo, users: usersRepo}
	return &svc.ServiceContext{
		Repositories: repos,
		Auth:         testRuntime(role, status),
	}
}

func testRuntime(role string, status string) *authruntime.Runtime {
	authRepo := &fakeAuthSessionRepository{activeSession: activeSessionRow(role, status)}
	return &authruntime.Runtime{
		Config: authruntime.Config{
			Enabled:           true,
			SessionCookieName: "cc_session",
			SessionTTLHours:   24,
		},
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
		CsrfSecretHash: "csrf-secret-hash",
		ExpiresAt:      pgtype.Timestamptz{Time: time.Date(2026, 5, 12, 10, 0, 0, 0, time.UTC), Valid: true},
		Email:          "actor@example.test",
		DisplayName:    "Actor User",
		Role:           role,
		Status:         status,
	}
}

func authedRequest(method string, target string, body string) *http.Request {
	req := httptest.NewRequest(method, target, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.AddCookie(&http.Cookie{Name: "cc_session", Value: "raw-session-token"})
	return req
}

func pathRequest(method string, target string, body string, userID string) *http.Request {
	req := authedRequest(method, target, body)
	return pathvar.WithVars(req, map[string]string{"userId": userID})
}

func testUser(id string, email string, role string) db.User {
	return db.User{
		ID:          id,
		Email:       email,
		DisplayName: "User " + id,
		Role:        role,
		Status:      "active",
		CreatedFrom: "google_sso",
	}
}

func assertUsersError(t *testing.T, rec *httptest.ResponseRecorder, status int, code string, message string) {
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
