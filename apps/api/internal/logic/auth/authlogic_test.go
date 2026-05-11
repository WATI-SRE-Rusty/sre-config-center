package auth

import (
	"context"
	"errors"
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
)

type fakeOIDCProvider struct {
	authStates []string
	user       authruntime.GoogleUser
}

func (f *fakeOIDCProvider) AuthCodeURL(state string) string {
	f.authStates = append(f.authStates, state)
	return "https://accounts.example.test/oauth?state=" + state
}

func (f *fakeOIDCProvider) ExchangeAndVerify(_ context.Context, _ string) (authruntime.GoogleUser, error) {
	return f.user, nil
}

type fakeAuthSessionRepository struct {
	createSessionParams []db.CreateSessionParams

	getActiveSessionByHashResult db.GetActiveSessionByHashRow
	getActiveSessionByHashParams []db.GetActiveSessionByHashParams

	revokeSessionByHashParams []db.RevokeSessionByHashParams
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
	return db.RoleAssignment{
		ID:        arg.ID,
		UserID:    arg.UserID,
		Role:      arg.Role,
		ScopeType: arg.ScopeType,
		GrantedAt: arg.GrantedAt,
	}, nil
}

func (f *fakeAuthSessionRepository) ListActiveRoleAssignmentsByUser(context.Context, string) ([]db.RoleAssignment, error) {
	return []db.RoleAssignment{{ID: "ra-existing", UserID: "usr-001", Role: "dev", ScopeType: "global"}}, nil
}

func (f *fakeAuthSessionRepository) CreateSession(_ context.Context, arg db.CreateSessionParams) (db.Session, error) {
	f.createSessionParams = append(f.createSessionParams, arg)
	return db.Session{
		ID:             arg.ID,
		UserID:         arg.UserID,
		SessionHash:    arg.SessionHash,
		CsrfSecretHash: arg.CsrfSecretHash,
		CreatedAt:      arg.CreatedAt,
		LastSeenAt:     arg.CreatedAt,
		ExpiresAt:      arg.ExpiresAt,
	}, nil
}

func (f *fakeAuthSessionRepository) GetActiveSessionByHash(_ context.Context, arg db.GetActiveSessionByHashParams) (db.GetActiveSessionByHashRow, error) {
	f.getActiveSessionByHashParams = append(f.getActiveSessionByHashParams, arg)
	return f.getActiveSessionByHashResult, nil
}

func (f *fakeAuthSessionRepository) TouchSessionLastSeen(context.Context, db.TouchSessionLastSeenParams) error {
	return nil
}

func (f *fakeAuthSessionRepository) RevokeSessionByHash(_ context.Context, arg db.RevokeSessionByHashParams) error {
	f.revokeSessionByHashParams = append(f.revokeSessionByHashParams, arg)
	return nil
}

func TestGoogleStartDelegatesToRuntimeRedirect(t *testing.T) {
	provider := &fakeOIDCProvider{}
	logic := NewGoogleStartLogic(context.Background(), &svc.ServiceContext{Auth: testRuntime(provider, &fakeAuthSessionRepository{})})
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/auth/google/start", nil)

	err := logic.GoogleStart(rec, req)

	if err != nil {
		t.Fatalf("GoogleStart() error = %v", err)
	}
	if rec.Code != http.StatusFound {
		t.Fatalf("GoogleStart() status = %d, want %d", rec.Code, http.StatusFound)
	}
	if got := rec.Header().Get("Location"); !strings.HasPrefix(got, "https://accounts.example.test/oauth?state=") {
		t.Fatalf("GoogleStart() Location = %q", got)
	}
	if len(provider.authStates) != 1 || provider.authStates[0] == "" {
		t.Fatalf("AuthCodeURL states = %v, want one non-empty state", provider.authStates)
	}
}

func TestGoogleCallbackDelegatesToRuntimeRedirect(t *testing.T) {
	repo := &fakeAuthSessionRepository{}
	provider := &fakeOIDCProvider{user: authruntime.GoogleUser{Email: "user@clare.ai", DisplayName: "Runtime User"}}
	logic := NewGoogleCallbackLogic(context.Background(), &svc.ServiceContext{Auth: testRuntime(provider, repo)})
	req := httptest.NewRequest(http.MethodGet, "/auth/google/callback?state=state-123&code=code-456", nil)
	req.AddCookie(&http.Cookie{Name: "cc_session_state", Value: "state-123"})
	rec := httptest.NewRecorder()

	err := logic.GoogleCallback(rec, req)

	if err != nil {
		t.Fatalf("GoogleCallback() error = %v", err)
	}
	if rec.Code != http.StatusFound {
		t.Fatalf("GoogleCallback() status = %d, want %d", rec.Code, http.StatusFound)
	}
	if got := rec.Header().Get("Location"); got != "https://app.example.test" {
		t.Fatalf("GoogleCallback() Location = %q", got)
	}
	if len(repo.createSessionParams) != 1 {
		t.Fatalf("CreateSession calls = %d, want 1", len(repo.createSessionParams))
	}
}

func TestGetSessionDelegatesToRuntime(t *testing.T) {
	repo := &fakeAuthSessionRepository{getActiveSessionByHashResult: testActiveSessionRow("admin")}
	logic := NewGetSessionLogic(context.Background(), &svc.ServiceContext{Auth: testRuntime(&fakeOIDCProvider{}, repo)})
	req := httptest.NewRequest(http.MethodGet, "/auth/session", nil)
	req.AddCookie(&http.Cookie{Name: "cc_session", Value: "raw-session-token"})

	got, err := logic.GetSession(req)

	if err != nil {
		t.Fatalf("GetSession() error = %v", err)
	}
	if !got.Authenticated || got.User.Role != "admin" || !got.PermissionsSummary.CanManageUsers {
		t.Fatalf("GetSession() response = %+v", got)
	}
	if len(repo.getActiveSessionByHashParams) != 1 || repo.getActiveSessionByHashParams[0].SessionHash != authruntime.HashToken("raw-session-token") {
		t.Fatalf("GetActiveSessionByHash params = %+v", repo.getActiveSessionByHashParams)
	}
}

func TestGetCsrfDelegatesToRuntime(t *testing.T) {
	repo := &fakeAuthSessionRepository{getActiveSessionByHashResult: testActiveSessionRow("dev")}
	logic := NewGetCsrfLogic(context.Background(), &svc.ServiceContext{Auth: testRuntime(&fakeOIDCProvider{}, repo)})
	req := httptest.NewRequest(http.MethodGet, "/auth/csrf", nil)
	req.AddCookie(&http.Cookie{Name: "cc_session", Value: "raw-session-token"})

	got, err := logic.GetCsrf(req)

	if err != nil {
		t.Fatalf("GetCsrf() error = %v", err)
	}
	want := authruntime.DeriveCSRFToken("raw-session-token", "csrf-secret-hash")
	if got.Token != want {
		t.Fatalf("GetCsrf() Token = %q, want %q", got.Token, want)
	}
}

func TestLogoutDelegatesToRuntime(t *testing.T) {
	repo := &fakeAuthSessionRepository{}
	logic := NewLogoutLogic(context.Background(), &svc.ServiceContext{Auth: testRuntime(&fakeOIDCProvider{}, repo)})
	req := httptest.NewRequest(http.MethodPost, "/auth/logout", nil)
	req.AddCookie(&http.Cookie{Name: "cc_session", Value: "raw-session-token"})
	rec := httptest.NewRecorder()

	err := logic.Logout(rec, req)

	if err != nil {
		t.Fatalf("Logout() error = %v", err)
	}
	if len(repo.revokeSessionByHashParams) != 1 || repo.revokeSessionByHashParams[0].SessionHash != authruntime.HashToken("raw-session-token") {
		t.Fatalf("RevokeSessionByHash params = %+v", repo.revokeSessionByHashParams)
	}
}

func TestAuthLogicReturnsClearErrorWhenRuntimeUnavailable(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/auth/session", nil)
	rec := httptest.NewRecorder()
	svcCtx := &svc.ServiceContext{}

	tests := []struct {
		name string
		err  error
	}{
		{name: "start", err: NewGoogleStartLogic(context.Background(), svcCtx).GoogleStart(rec, req)},
		{name: "callback", err: NewGoogleCallbackLogic(context.Background(), svcCtx).GoogleCallback(rec, req)},
		{name: "session", err: func() error {
			_, err := NewGetSessionLogic(context.Background(), svcCtx).GetSession(req)
			return err
		}()},
		{name: "csrf", err: func() error {
			_, err := NewGetCsrfLogic(context.Background(), svcCtx).GetCsrf(req)
			return err
		}()},
		{name: "logout", err: NewLogoutLogic(context.Background(), svcCtx).Logout(rec, req)},
	}

	for _, tt := range tests {
		if !errors.Is(tt.err, ErrAuthRuntimeUnavailable) {
			t.Fatalf("%s error = %v, want ErrAuthRuntimeUnavailable", tt.name, tt.err)
		}
	}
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

func testActiveSessionRow(role string) db.GetActiveSessionByHashRow {
	return db.GetActiveSessionByHashRow{
		ID:             "ses-001",
		UserID:         "usr-001",
		SessionHash:    "session-hash",
		CsrfSecretHash: "csrf-secret-hash",
		ExpiresAt:      pgtype.Timestamptz{Time: time.Date(2026, 5, 12, 9, 30, 0, 0, time.UTC), Valid: true},
		Email:          "user@clare.ai",
		DisplayName:    "Runtime User",
		Role:           role,
		Status:         "active",
	}
}
