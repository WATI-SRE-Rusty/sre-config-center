package auth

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

type fakeOIDCProvider struct {
	user authruntime.GoogleUser
}

func (f *fakeOIDCProvider) AuthCodeURL(state string) string {
	return "https://accounts.example.test/oauth?state=" + state
}

func (f *fakeOIDCProvider) ExchangeAndVerify(context.Context, string) (authruntime.GoogleUser, error) {
	return f.user, nil
}

type fakeAuthSessionRepository struct {
	createSessionParams []db.CreateSessionParams

	getActiveSessionByHashResult db.GetActiveSessionByHashRow
	getActiveSessionByHashErr    error
}

var _ repository.AuthSessionRepository = (*fakeAuthSessionRepository)(nil)

func (f *fakeAuthSessionRepository) GetUserByEmail(context.Context, string) (db.User, error) {
	return db.User{}, nil
}

func (f *fakeAuthSessionRepository) UpsertGoogleUser(_ context.Context, arg db.UpsertGoogleUserParams) (db.User, error) {
	return db.User{
		ID:          arg.ID,
		Email:       arg.Lower,
		DisplayName: arg.DisplayName,
		AvatarUrl:   arg.AvatarUrl,
		Role:        "dev",
		Status:      "active",
		CreatedFrom: "google_sso",
	}, nil
}

func (f *fakeAuthSessionRepository) CreateRoleAssignment(_ context.Context, arg db.CreateRoleAssignmentParams) (db.RoleAssignment, error) {
	return db.RoleAssignment{ID: arg.ID, UserID: arg.UserID, Role: arg.Role, ScopeType: arg.ScopeType}, nil
}

func (f *fakeAuthSessionRepository) ListActiveRoleAssignmentsByUser(context.Context, string) ([]db.RoleAssignment, error) {
	return []db.RoleAssignment{{ID: "ra-existing", UserID: "usr-001", Role: "dev", ScopeType: "global"}}, nil
}

func (f *fakeAuthSessionRepository) CreateSession(_ context.Context, arg db.CreateSessionParams) (db.Session, error) {
	f.createSessionParams = append(f.createSessionParams, arg)
	return db.Session{ID: arg.ID, UserID: arg.UserID, SessionHash: arg.SessionHash, CsrfSecretHash: arg.CsrfSecretHash, ExpiresAt: arg.ExpiresAt}, nil
}

func (f *fakeAuthSessionRepository) GetActiveSessionByHash(context.Context, db.GetActiveSessionByHashParams) (db.GetActiveSessionByHashRow, error) {
	if f.getActiveSessionByHashErr != nil {
		return db.GetActiveSessionByHashRow{}, f.getActiveSessionByHashErr
	}
	if f.getActiveSessionByHashResult.ID != "" {
		return f.getActiveSessionByHashResult, nil
	}
	return db.GetActiveSessionByHashRow{ID: "ses-001", UserID: "usr-001", CsrfSecretHash: "csrf-secret-hash", ExpiresAt: pgtype.Timestamptz{Time: time.Now().Add(time.Hour), Valid: true}, Email: "user@clare.ai", Role: "dev", Status: "active"}, nil
}

func (f *fakeAuthSessionRepository) TouchSessionLastSeen(context.Context, db.TouchSessionLastSeenParams) error {
	return nil
}

func (f *fakeAuthSessionRepository) RevokeSessionByHash(context.Context, db.RevokeSessionByHashParams) error {
	return nil
}

func TestGoogleStartHandlerDelegatesRedirectWithoutAppendingOK(t *testing.T) {
	handler := GoogleStartHandler(&svc.ServiceContext{Auth: testRuntime(&fakeOIDCProvider{}, &fakeAuthSessionRepository{})})
	rec := httptest.NewRecorder()

	handler(rec, httptest.NewRequest(http.MethodGet, "/auth/google/start", nil))

	if rec.Code != http.StatusFound {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusFound)
	}
	if got := rec.Header().Get("Location"); !strings.HasPrefix(got, "https://accounts.example.test/oauth?state=") {
		t.Fatalf("Location = %q", got)
	}
	if strings.Contains(rec.Body.String(), "OK") {
		t.Fatalf("body contains appended OK response: %q", rec.Body.String())
	}
}

func TestGoogleCallbackHandlerDelegatesRedirectWithoutAppendingOK(t *testing.T) {
	repo := &fakeAuthSessionRepository{}
	handler := GoogleCallbackHandler(&svc.ServiceContext{Auth: testRuntime(&fakeOIDCProvider{user: authruntime.GoogleUser{Email: "user@clare.ai", DisplayName: "Runtime User"}}, repo)})
	req := httptest.NewRequest(http.MethodGet, "/auth/google/callback?state=state-123&code=code-456", nil)
	req.AddCookie(&http.Cookie{Name: "cc_session_state", Value: "state-123"})
	rec := httptest.NewRecorder()

	handler(rec, req)

	if rec.Code != http.StatusFound {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusFound)
	}
	if got := rec.Header().Get("Location"); got != "https://app.example.test" {
		t.Fatalf("Location = %q", got)
	}
	if len(repo.createSessionParams) != 1 {
		t.Fatalf("CreateSession calls = %d, want 1", len(repo.createSessionParams))
	}
	if strings.Contains(rec.Body.String(), "OK") {
		t.Fatalf("body contains appended OK response: %q", rec.Body.String())
	}
}

func TestLogoutHandlerLetsRuntimeOwnSuccessfulResponse(t *testing.T) {
	handler := LogoutHandler(&svc.ServiceContext{Auth: testRuntime(&fakeOIDCProvider{}, &fakeAuthSessionRepository{})})
	req := httptest.NewRequest(http.MethodPost, "/auth/logout", nil)
	req.AddCookie(&http.Cookie{Name: "cc_session", Value: "raw-session-token"})
	rec := httptest.NewRecorder()

	handler(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if rec.Body.Len() != 0 {
		t.Fatalf("body = %q, want empty runtime-owned response", rec.Body.String())
	}
	if cookie := findCookie(t, rec.Result().Cookies(), "cc_session"); cookie.Value != "" || cookie.MaxAge != -1 {
		t.Fatalf("clear session cookie = %+v", cookie)
	}
}

func TestGetSessionHandlerReturns401ForMissingSession(t *testing.T) {
	handler := GetSessionHandler(&svc.ServiceContext{Auth: testRuntime(&fakeOIDCProvider{}, &fakeAuthSessionRepository{})})
	rec := httptest.NewRecorder()

	handler(rec, httptest.NewRequest(http.MethodGet, "/auth/session", nil))

	assertAuthError(t, rec, http.StatusUnauthorized, "unauthenticated", "authentication required")
}

func TestGetCsrfHandlerReturns401ForInvalidSession(t *testing.T) {
	handler := GetCsrfHandler(&svc.ServiceContext{Auth: testRuntime(&fakeOIDCProvider{}, &fakeAuthSessionRepository{getActiveSessionByHashErr: pgx.ErrNoRows})})
	req := httptest.NewRequest(http.MethodGet, "/auth/csrf", nil)
	req.AddCookie(&http.Cookie{Name: "cc_session", Value: "invalid-token"})
	rec := httptest.NewRecorder()

	handler(rec, req)

	assertAuthError(t, rec, http.StatusUnauthorized, "unauthenticated", "authentication required")
}

func TestGetSessionHandlerReturns403ForSuspendedUser(t *testing.T) {
	handler := GetSessionHandler(&svc.ServiceContext{Auth: testRuntime(&fakeOIDCProvider{}, &fakeAuthSessionRepository{
		getActiveSessionByHashResult: suspendedSessionRow(),
	})})
	req := httptest.NewRequest(http.MethodGet, "/auth/session", nil)
	req.AddCookie(&http.Cookie{Name: "cc_session", Value: "raw-session-token"})
	rec := httptest.NewRecorder()

	handler(rec, req)

	assertAuthError(t, rec, http.StatusForbidden, "user_suspended", "user is suspended")
}

func TestGetCsrfHandlerReturns403ForSuspendedUser(t *testing.T) {
	handler := GetCsrfHandler(&svc.ServiceContext{Auth: testRuntime(&fakeOIDCProvider{}, &fakeAuthSessionRepository{
		getActiveSessionByHashResult: suspendedSessionRow(),
	})})
	req := httptest.NewRequest(http.MethodGet, "/auth/csrf", nil)
	req.AddCookie(&http.Cookie{Name: "cc_session", Value: "raw-session-token"})
	rec := httptest.NewRecorder()

	handler(rec, req)

	assertAuthError(t, rec, http.StatusForbidden, "user_suspended", "user is suspended")
}

func TestGetSessionHandlerReturns503WhenRuntimeUnavailable(t *testing.T) {
	handler := GetSessionHandler(&svc.ServiceContext{})
	rec := httptest.NewRecorder()

	handler(rec, httptest.NewRequest(http.MethodGet, "/auth/session", nil))

	assertAuthError(t, rec, http.StatusServiceUnavailable, "auth_unavailable", "auth service unavailable")
}

func testRuntime(provider authruntime.OIDCProvider, repo *fakeAuthSessionRepository) *authruntime.Runtime {
	now := time.Date(2026, 5, 11, 9, 30, 0, 0, time.UTC)
	return &authruntime.Runtime{
		Config: authruntime.Config{
			Enabled:           true,
			AllowedDomain:     "clare.ai",
			SessionCookieName: "cc_session",
			SessionTTLHours:   24,
			AppRedirectURL:    "https://app.example.test",
		},
		Provider: provider,
		Sessions: &authruntime.SessionManager{
			Config: authruntime.Config{AllowedDomain: "clare.ai", SessionCookieName: "cc_session", SessionTTLHours: 24},
			Repo:   repo,
			Now:    func() time.Time { return now },
			NewID:  func(prefix string) string { return prefix + "-001" },
		},
	}
}

func assertAuthError(t *testing.T, rec *httptest.ResponseRecorder, status int, code string, message string) {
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
	if strings.Contains(rec.Body.String(), "auth runtime is unavailable") {
		t.Fatalf("error response leaked internal error: %q", rec.Body.String())
	}
}

func suspendedSessionRow() db.GetActiveSessionByHashRow {
	return db.GetActiveSessionByHashRow{
		ID:             "ses-001",
		UserID:         "usr-001",
		CsrfSecretHash: "csrf-secret-hash",
		ExpiresAt:      pgtype.Timestamptz{Time: time.Now().Add(time.Hour), Valid: true},
		Email:          "user@clare.ai",
		Role:           "dev",
		Status:         "suspended",
	}
}

func findCookie(t *testing.T, cookies []*http.Cookie, name string) *http.Cookie {
	t.Helper()
	for _, cookie := range cookies {
		if cookie.Name == name {
			return cookie
		}
	}
	t.Fatalf("cookie %q not found in %v", name, cookies)
	return nil
}
