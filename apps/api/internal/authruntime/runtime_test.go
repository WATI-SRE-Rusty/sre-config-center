package authruntime

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/wati/config-center/apps/api/internal/repository/db"
)

type fakeOIDCProvider struct {
	authStates []string
	user       GoogleUser
	err        error
	codes      []string
}

func (f *fakeOIDCProvider) AuthCodeURL(state string) string {
	f.authStates = append(f.authStates, state)
	return "https://accounts.google.com/o/oauth2/v2/auth?state=" + state
}

func (f *fakeOIDCProvider) ExchangeAndVerify(_ context.Context, code string) (GoogleUser, error) {
	f.codes = append(f.codes, code)
	if f.err != nil {
		return GoogleUser{}, f.err
	}
	return f.user, nil
}

func TestRuntimeStartSetsAuthStateCookieAndRedirectsToProviderURL(t *testing.T) {
	provider := &fakeOIDCProvider{}
	runtime := testRuntime(provider, &fakeAuthSessionRepository{})

	rec := httptest.NewRecorder()
	err := runtime.Start(rec, httptest.NewRequest(http.MethodGet, "/auth/start", nil))

	if err != nil {
		t.Fatalf("Start() error = %v", err)
	}
	if rec.Code != http.StatusFound {
		t.Fatalf("Start() status = %d, want %d", rec.Code, http.StatusFound)
	}
	if got := rec.Header().Get("Location"); !strings.HasPrefix(got, "https://accounts.google.com/o/oauth2/v2/auth?state=") {
		t.Fatalf("Start() Location = %q", got)
	}
	if len(provider.authStates) != 1 || provider.authStates[0] == "" {
		t.Fatalf("AuthCodeURL states = %v, want one non-empty state", provider.authStates)
	}
	cookie := findCookie(t, rec.Result().Cookies(), "cc_session_state")
	if cookie.Value != provider.authStates[0] {
		t.Fatalf("state cookie = %q, want %q", cookie.Value, provider.authStates[0])
	}
	if !cookie.HttpOnly || cookie.Secure || cookie.Path != "/" || cookie.SameSite != http.SameSiteLaxMode {
		t.Fatalf("state cookie security attributes = %+v", cookie)
	}
	if time.Until(cookie.Expires) <= 0 || time.Until(cookie.Expires) > 11*time.Minute {
		t.Fatalf("state cookie Expires = %v, want short future expiry", cookie.Expires)
	}
}

func TestRuntimeCallbackValidatesStateCreatesSessionSetsSessionCookieClearsStateAndRedirects(t *testing.T) {
	repo := &fakeAuthSessionRepository{}
	provider := &fakeOIDCProvider{user: GoogleUser{Email: "User@Clare.AI", DisplayName: "Config User", AvatarURL: "https://example.com/avatar.png"}}
	runtime := testRuntime(provider, repo)

	req := httptest.NewRequest(http.MethodGet, "/auth/callback?state=state-123&code=code-456", nil)
	req.AddCookie(&http.Cookie{Name: "cc_session_state", Value: "state-123"})
	req.Header.Set("User-Agent", "runtime-test")
	req.RemoteAddr = "203.0.113.10:4567"
	rec := httptest.NewRecorder()

	err := runtime.Callback(rec, req)

	if err != nil {
		t.Fatalf("Callback() error = %v", err)
	}
	if rec.Code != http.StatusFound {
		t.Fatalf("Callback() status = %d, want %d", rec.Code, http.StatusFound)
	}
	if got := rec.Header().Get("Location"); got != "https://app.example.com" {
		t.Fatalf("Callback() Location = %q", got)
	}
	if len(provider.codes) != 1 || provider.codes[0] != "code-456" {
		t.Fatalf("ExchangeAndVerify codes = %v, want [code-456]", provider.codes)
	}
	if len(repo.createSessionParams) != 1 {
		t.Fatalf("CreateSession calls = %d, want 1", len(repo.createSessionParams))
	}
	if got := repo.createSessionParams[0].IpAddress.String; got != "203.0.113.10" {
		t.Fatalf("CreateSession IpAddress = %q", got)
	}
	if got := repo.createSessionParams[0].UserAgent.String; got != "runtime-test" {
		t.Fatalf("CreateSession UserAgent = %q", got)
	}
	sessionCookie := findCookie(t, rec.Result().Cookies(), "cc_session")
	if sessionCookie.Value == "" {
		t.Fatalf("session cookie value is empty")
	}
	if sessionCookie.Expires.IsZero() || !sessionCookie.HttpOnly || sessionCookie.Secure {
		t.Fatalf("session cookie attributes = %+v", sessionCookie)
	}
	stateCookie := findCookie(t, rec.Result().Cookies(), "cc_session_state")
	if stateCookie.Value != "" || stateCookie.MaxAge != -1 {
		t.Fatalf("state clear cookie = %+v", stateCookie)
	}
}

func TestRuntimeCallbackInvalidDomainReturnsErrorAndDoesNotSetSessionCookie(t *testing.T) {
	provider := &fakeOIDCProvider{user: GoogleUser{Email: "user@example.com", DisplayName: "Blocked User"}}
	runtime := testRuntime(provider, &fakeAuthSessionRepository{})

	req := httptest.NewRequest(http.MethodGet, "/auth/callback?state=state-123&code=code-456", nil)
	req.AddCookie(&http.Cookie{Name: "cc_session_state", Value: "state-123"})
	rec := httptest.NewRecorder()

	err := runtime.Callback(rec, req)

	if err == nil {
		t.Fatalf("Callback() error = nil, want domain rejection")
	}
	if cookieNamed(rec.Result().Cookies(), "cc_session") != nil {
		t.Fatalf("Callback() set session cookie for invalid domain")
	}
}

func TestRuntimeGetSessionReturnsPopulatedSessionResponseForActiveSession(t *testing.T) {
	expiresAt := time.Date(2026, 2, 3, 4, 5, 6, 0, time.UTC)
	repo := &fakeAuthSessionRepository{getActiveSessionByHashResult: db.GetActiveSessionByHashRow{
		ID:             "ses-001",
		UserID:         "usr-001",
		CsrfSecretHash: "csrf-secret-hash",
		ExpiresAt:      timestamptz(expiresAt),
		Email:          "user@clare.ai",
		DisplayName:    "Config User",
		AvatarUrl:      nullableText("https://example.com/avatar.png"),
		Role:           "sre",
		Status:         "active",
	}}
	runtime := testRuntime(&fakeOIDCProvider{}, repo)
	req := httptest.NewRequest(http.MethodGet, "/auth/session", nil)
	req.AddCookie(&http.Cookie{Name: "cc_session", Value: "raw-session-token"})

	got, err := runtime.GetSession(req)

	if err != nil {
		t.Fatalf("GetSession() error = %v", err)
	}
	if !got.Authenticated {
		t.Fatalf("GetSession() Authenticated = false")
	}
	if got.User.Id != "usr-001" || got.User.Email != "user@clare.ai" || got.User.DisplayName != "Config User" || got.User.AvatarUrl == "" || got.User.Role != "sre" || got.User.Status != "active" || got.User.CreatedFrom != "google_sso" {
		t.Fatalf("GetSession() User = %+v", got.User)
	}
	if !got.PermissionsSummary.CanManageUsers || !got.PermissionsSummary.CanDirectApply || !got.PermissionsSummary.CanViewSecretDirectly || !got.PermissionsSummary.CanApproveRequests {
		t.Fatalf("GetSession() PermissionsSummary = %+v", got.PermissionsSummary)
	}
	if got.Session.ExpiresAt != "2026-02-03T04:05:06Z" || !got.Session.CsrfRequired {
		t.Fatalf("GetSession() Session = %+v", got.Session)
	}
	if len(repo.getActiveSessionByHashParams) != 1 || repo.getActiveSessionByHashParams[0].SessionHash != HashToken("raw-session-token") {
		t.Fatalf("GetActiveSessionByHash params = %+v", repo.getActiveSessionByHashParams)
	}
}

func TestRuntimeGetSessionUsesSelectedRoleForPermissionSummary(t *testing.T) {
	repo := &fakeAuthSessionRepository{getActiveSessionByHashResult: db.GetActiveSessionByHashRow{
		ID:             "ses-001",
		UserID:         "usr-001",
		CsrfSecretHash: "csrf-secret-hash",
		ExpiresAt:      timestamptz(time.Now().Add(time.Hour)),
		Email:          "user@clare.ai",
		DisplayName:    "Config User",
		Role:           "admin",
		Status:         "active",
	}}
	runtime := testRuntime(&fakeOIDCProvider{}, repo)
	req := httptest.NewRequest(http.MethodGet, "/auth/session", nil)
	req.AddCookie(&http.Cookie{Name: "cc_session", Value: "raw-session-token"})

	got, err := runtime.GetSession(req)

	if err != nil {
		t.Fatalf("GetSession() error = %v", err)
	}
	if got.User.Role != "admin" {
		t.Fatalf("GetSession() User.Role = %q, want active assignment role admin", got.User.Role)
	}
	if !got.PermissionsSummary.CanManageUsers || !got.PermissionsSummary.CanDirectApply || !got.PermissionsSummary.CanApproveRequests {
		t.Fatalf("GetSession() PermissionsSummary = %+v, want admin permissions from selected role", got.PermissionsSummary)
	}
}

func TestRuntimeGetSessionRejectsSuspendedUser(t *testing.T) {
	repo := &fakeAuthSessionRepository{getActiveSessionByHashResult: db.GetActiveSessionByHashRow{
		ID:             "ses-001",
		UserID:         "usr-001",
		CsrfSecretHash: "csrf-secret-hash",
		ExpiresAt:      timestamptz(time.Now().Add(time.Hour)),
		Email:          "user@clare.ai",
		Role:           "sre",
		Status:         "suspended",
	}}
	runtime := testRuntime(&fakeOIDCProvider{}, repo)
	req := httptest.NewRequest(http.MethodGet, "/auth/session", nil)
	req.AddCookie(&http.Cookie{Name: "cc_session", Value: "raw-session-token"})

	got, err := runtime.GetSession(req)

	if !errors.Is(err, ErrUserSuspended) {
		t.Fatalf("GetSession() error = %v, want %v", err, ErrUserSuspended)
	}
	if got != nil {
		t.Fatalf("GetSession() response = %+v, want nil", got)
	}
}

func TestRuntimeCurrentActorReturnsActiveUser(t *testing.T) {
	repo := &fakeAuthSessionRepository{getActiveSessionByHashResult: db.GetActiveSessionByHashRow{
		ID:             "ses-001",
		UserID:         "usr-001",
		CsrfSecretHash: "csrf-secret-hash",
		ExpiresAt:      timestamptz(time.Now().Add(time.Hour)),
		Email:          "user@clare.ai",
		DisplayName:    "Config User",
		Role:           "sre",
		Status:         "active",
	}}
	runtime := testRuntime(&fakeOIDCProvider{}, repo)
	req := httptest.NewRequest(http.MethodGet, "/users", nil)
	req.AddCookie(&http.Cookie{Name: "cc_session", Value: "raw-session-token"})

	got, err := runtime.CurrentActor(req)

	if err != nil {
		t.Fatalf("CurrentActor() error = %v", err)
	}
	if got.UserID != "usr-001" || got.Email != "user@clare.ai" || got.Role != "sre" || got.Status != "active" {
		t.Fatalf("CurrentActor() = %+v", got)
	}
	if len(repo.getActiveSessionByHashParams) != 1 || repo.getActiveSessionByHashParams[0].SessionHash != HashToken("raw-session-token") {
		t.Fatalf("GetActiveSessionByHash params = %+v", repo.getActiveSessionByHashParams)
	}
}

func TestRuntimeCurrentActorRejectsSuspendedUser(t *testing.T) {
	repo := &fakeAuthSessionRepository{getActiveSessionByHashResult: db.GetActiveSessionByHashRow{
		ID:             "ses-001",
		UserID:         "usr-001",
		CsrfSecretHash: "csrf-secret-hash",
		ExpiresAt:      timestamptz(time.Now().Add(time.Hour)),
		Email:          "user@clare.ai",
		Role:           "sre",
		Status:         "suspended",
	}}
	runtime := testRuntime(&fakeOIDCProvider{}, repo)
	req := httptest.NewRequest(http.MethodGet, "/users", nil)
	req.AddCookie(&http.Cookie{Name: "cc_session", Value: "raw-session-token"})

	got, err := runtime.CurrentActor(req)

	if !errors.Is(err, ErrUserSuspended) {
		t.Fatalf("CurrentActor() error = %v, want %v", err, ErrUserSuspended)
	}
	if got != (Actor{}) {
		t.Fatalf("CurrentActor() actor = %+v, want zero value", got)
	}
}

func TestRuntimeGetCSRFReturnsTokenForActiveSession(t *testing.T) {
	repo := &fakeAuthSessionRepository{getActiveSessionByHashResult: db.GetActiveSessionByHashRow{
		ID:             "ses-001",
		UserID:         "usr-001",
		CsrfSecretHash: "csrf-secret-hash",
		ExpiresAt:      timestamptz(time.Now().Add(time.Hour)),
		Email:          "user@clare.ai",
		Role:           "dev",
		Status:         "active",
	}}
	runtime := testRuntime(&fakeOIDCProvider{}, repo)
	req := httptest.NewRequest(http.MethodGet, "/auth/csrf", nil)
	req.AddCookie(&http.Cookie{Name: "cc_session", Value: "raw-session-token"})

	got, err := runtime.GetCSRF(req)

	if err != nil {
		t.Fatalf("GetCSRF() error = %v", err)
	}
	want := DeriveCSRFToken("raw-session-token", "csrf-secret-hash")
	if got.Token != want {
		t.Fatalf("GetCSRF() Token = %q, want %q", got.Token, want)
	}
}

func TestRuntimeGetCSRFRejectsSuspendedUser(t *testing.T) {
	repo := &fakeAuthSessionRepository{getActiveSessionByHashResult: db.GetActiveSessionByHashRow{
		ID:             "ses-001",
		UserID:         "usr-001",
		CsrfSecretHash: "csrf-secret-hash",
		ExpiresAt:      timestamptz(time.Now().Add(time.Hour)),
		Email:          "user@clare.ai",
		Role:           "dev",
		Status:         "suspended",
	}}
	runtime := testRuntime(&fakeOIDCProvider{}, repo)
	req := httptest.NewRequest(http.MethodGet, "/auth/csrf", nil)
	req.AddCookie(&http.Cookie{Name: "cc_session", Value: "raw-session-token"})

	got, err := runtime.GetCSRF(req)

	if !errors.Is(err, ErrUserSuspended) {
		t.Fatalf("GetCSRF() error = %v, want %v", err, ErrUserSuspended)
	}
	if got != nil {
		t.Fatalf("GetCSRF() response = %+v, want nil", got)
	}
}

func TestRuntimeLogoutRevokesSessionAndClearsCookie(t *testing.T) {
	repo := &fakeAuthSessionRepository{}
	runtime := testRuntime(&fakeOIDCProvider{}, repo)
	req := httptest.NewRequest(http.MethodPost, "/auth/logout", nil)
	req.AddCookie(&http.Cookie{Name: "cc_session", Value: "raw-session-token"})
	rec := httptest.NewRecorder()

	err := runtime.Logout(rec, req)

	if err != nil {
		t.Fatalf("Logout() error = %v", err)
	}
	if len(repo.revokeSessionByHashParams) != 1 {
		t.Fatalf("RevokeSessionByHash calls = %d, want 1", len(repo.revokeSessionByHashParams))
	}
	if got := repo.revokeSessionByHashParams[0].SessionHash; got != HashToken("raw-session-token") {
		t.Fatalf("RevokeSessionByHash SessionHash = %q", got)
	}
	cookie := findCookie(t, rec.Result().Cookies(), "cc_session")
	if cookie.Value != "" || cookie.MaxAge != -1 {
		t.Fatalf("clear session cookie = %+v", cookie)
	}
}

func testRuntime(provider OIDCProvider, repo *fakeAuthSessionRepository) *Runtime {
	return &Runtime{
		Config: Config{
			Enabled:           true,
			AllowedDomain:     "clare.ai",
			SessionCookieName: "cc_session",
			SessionTTLHours:   24,
			CookieSecure:      false,
			AppRedirectURL:    "https://app.example.com",
		},
		Provider: provider,
		Sessions: &SessionManager{
			Config: Config{AllowedDomain: "clare.ai", SessionCookieName: "cc_session", SessionTTLHours: 24},
			Repo:   repo,
			Now:    func() time.Time { return time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC) },
			NewID:  func(prefix string) string { return prefix + "-001" },
		},
	}
}

func findCookie(t *testing.T, cookies []*http.Cookie, name string) *http.Cookie {
	t.Helper()
	cookie := cookieNamed(cookies, name)
	if cookie == nil {
		t.Fatalf("cookie %q not found in %v", name, cookies)
	}
	return cookie
}

func cookieNamed(cookies []*http.Cookie, name string) *http.Cookie {
	for _, cookie := range cookies {
		if cookie.Name == name {
			return cookie
		}
	}
	return nil
}
