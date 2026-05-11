package authruntime

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/wati/config-center/apps/api/internal/repository/db"
)

func TestBootstrapUserAndCreateSessionStoresOnlyHashedSessionAndCSRFValues(t *testing.T) {
	repo := &fakeAuthSessionRepository{}
	manager := newTestSessionManager(repo, fixedSessionNow())

	created, err := manager.BootstrapUserAndCreateSession(context.Background(), GoogleUser{
		Email:       " Alice.Chen@CLARE.AI ",
		DisplayName: "Alice Chen",
		AvatarURL:   "https://example.test/alice.png",
	}, "203.0.113.10", "test-agent")
	if err != nil {
		t.Fatalf("BootstrapUserAndCreateSession() error = %v", err)
	}

	if created.Token == "" {
		t.Fatalf("BootstrapUserAndCreateSession() returned empty token")
	}
	if len(repo.createSessionParams) != 1 {
		t.Fatalf("CreateSession calls = %d, want 1", len(repo.createSessionParams))
	}

	arg := repo.createSessionParams[0]
	if arg.SessionHash == created.Token {
		t.Fatalf("CreateSession stored raw session token")
	}
	if arg.SessionHash != HashToken(created.Token) {
		t.Fatalf("CreateSession SessionHash = %q, want hash of returned token", arg.SessionHash)
	}
	if arg.CsrfSecretHash == "" {
		t.Fatalf("CreateSession CsrfSecretHash is empty")
	}
	if strings.Contains(arg.CsrfSecretHash, created.Token) {
		t.Fatalf("CreateSession CsrfSecretHash contains raw session token")
	}
	if arg.CsrfSecretHash == HashToken(created.Token) {
		t.Fatalf("CreateSession CsrfSecretHash reused session token hash")
	}
}

func TestBootstrapUserAndCreateSessionUsesConfiguredTTLFromManagerNow(t *testing.T) {
	now := fixedSessionNow()
	repo := &fakeAuthSessionRepository{}
	manager := newTestSessionManager(repo, now)
	manager.Config.SessionTTLHours = 8

	created, err := manager.BootstrapUserAndCreateSession(context.Background(), GoogleUser{
		Email:       "alice@clare.ai",
		DisplayName: "Alice Chen",
	}, "203.0.113.10", "test-agent")
	if err != nil {
		t.Fatalf("BootstrapUserAndCreateSession() error = %v", err)
	}

	wantExpiresAt := now.Add(8 * time.Hour)
	if !created.ExpiresAt.Equal(wantExpiresAt) {
		t.Fatalf("CreatedSession ExpiresAt = %v, want %v", created.ExpiresAt, wantExpiresAt)
	}
	if len(repo.createSessionParams) != 1 {
		t.Fatalf("CreateSession calls = %d, want 1", len(repo.createSessionParams))
	}
	if got := repo.createSessionParams[0].CreatedAt.Time; !got.Equal(now) {
		t.Fatalf("CreateSession CreatedAt = %v, want %v", got, now)
	}
	if got := repo.createSessionParams[0].ExpiresAt.Time; !got.Equal(wantExpiresAt) {
		t.Fatalf("CreateSession ExpiresAt = %v, want %v", got, wantExpiresAt)
	}
}

func TestBootstrapUserAndCreateSessionCreatesDefaultDevRoleOnFirstLogin(t *testing.T) {
	now := fixedSessionNow()
	repo := &fakeAuthSessionRepository{}
	manager := newTestSessionManager(repo, now)

	_, err := manager.BootstrapUserAndCreateSession(context.Background(), GoogleUser{
		Email:       "alice@clare.ai",
		DisplayName: "Alice Chen",
	}, "203.0.113.10", "test-agent")
	if err != nil {
		t.Fatalf("BootstrapUserAndCreateSession() error = %v", err)
	}

	if len(repo.createRoleAssignmentParams) != 1 {
		t.Fatalf("CreateRoleAssignment calls = %d, want 1", len(repo.createRoleAssignmentParams))
	}
	arg := repo.createRoleAssignmentParams[0]
	if arg.ID != "ra-002" {
		t.Fatalf("CreateRoleAssignment ID = %q, want %q", arg.ID, "ra-002")
	}
	if arg.UserID != "usr-001" || arg.Role != "dev" || arg.ScopeType != "global" {
		t.Fatalf("CreateRoleAssignment params = %+v, want global dev for user usr-001", arg)
	}
	if arg.ServiceName.Valid || arg.EnvironmentName.Valid || arg.GrantedBy.Valid {
		t.Fatalf("CreateRoleAssignment nullable scope/granter fields = service:%v env:%v grantedBy:%v, want null", arg.ServiceName, arg.EnvironmentName, arg.GrantedBy)
	}
	if got := arg.GrantedAt.Time; !got.Equal(now) {
		t.Fatalf("CreateRoleAssignment GrantedAt = %v, want %v", got, now)
	}
}

func TestBootstrapUserAndCreateSessionSkipsDefaultRoleWhenActiveRoleExists(t *testing.T) {
	repo := &fakeAuthSessionRepository{
		activeRoleAssignments: []db.RoleAssignment{{ID: "ra-existing", UserID: "usr-001", Role: "admin", ScopeType: "global"}},
	}
	manager := newTestSessionManager(repo, fixedSessionNow())

	_, err := manager.BootstrapUserAndCreateSession(context.Background(), GoogleUser{
		Email:       "alice@clare.ai",
		DisplayName: "Alice Chen",
	}, "203.0.113.10", "test-agent")
	if err != nil {
		t.Fatalf("BootstrapUserAndCreateSession() error = %v", err)
	}

	if len(repo.createRoleAssignmentParams) != 0 {
		t.Fatalf("CreateRoleAssignment calls = %d, want 0", len(repo.createRoleAssignmentParams))
	}
}

func TestBootstrapUserAndCreateSessionRejectsNonClareEmailBeforeSessionCreation(t *testing.T) {
	repo := &fakeAuthSessionRepository{}
	manager := newTestSessionManager(repo, fixedSessionNow())

	_, err := manager.BootstrapUserAndCreateSession(context.Background(), GoogleUser{
		Email:       "alice@example.com",
		DisplayName: "Alice Chen",
	}, "203.0.113.10", "test-agent")
	if err == nil {
		t.Fatalf("BootstrapUserAndCreateSession() error = nil, want rejection")
	}
	if len(repo.upsertGoogleUserParams) != 0 {
		t.Fatalf("UpsertGoogleUser calls = %d, want 0", len(repo.upsertGoogleUserParams))
	}
	if len(repo.createSessionParams) != 0 {
		t.Fatalf("CreateSession calls = %d, want 0", len(repo.createSessionParams))
	}
}

func TestBootstrapUserAndCreateSessionAcceptsConfiguredAllowedDomain(t *testing.T) {
	repo := &fakeAuthSessionRepository{}
	manager := newTestSessionManager(repo, fixedSessionNow())
	manager.Config.AllowedDomain = " example.com "

	_, err := manager.BootstrapUserAndCreateSession(context.Background(), GoogleUser{
		Email:       " Alice@EXAMPLE.COM ",
		DisplayName: "Alice Chen",
	}, "203.0.113.10", "test-agent")
	if err != nil {
		t.Fatalf("BootstrapUserAndCreateSession() error = %v", err)
	}
	if len(repo.upsertGoogleUserParams) != 1 {
		t.Fatalf("UpsertGoogleUser calls = %d, want 1", len(repo.upsertGoogleUserParams))
	}
	if got := repo.upsertGoogleUserParams[0].Lower; got != "alice@example.com" {
		t.Fatalf("UpsertGoogleUser Lower = %q, want normalized email", got)
	}
	if len(repo.createSessionParams) != 1 {
		t.Fatalf("CreateSession calls = %d, want 1", len(repo.createSessionParams))
	}
}

func TestBootstrapUserAndCreateSessionRejectsEmailOutsideConfiguredAllowedDomain(t *testing.T) {
	repo := &fakeAuthSessionRepository{}
	manager := newTestSessionManager(repo, fixedSessionNow())
	manager.Config.AllowedDomain = "example.com"

	_, err := manager.BootstrapUserAndCreateSession(context.Background(), GoogleUser{
		Email:       "alice@clare.ai",
		DisplayName: "Alice Chen",
	}, "203.0.113.10", "test-agent")
	if err == nil {
		t.Fatalf("BootstrapUserAndCreateSession() error = nil, want rejection")
	}
	if len(repo.upsertGoogleUserParams) != 0 {
		t.Fatalf("UpsertGoogleUser calls = %d, want 0", len(repo.upsertGoogleUserParams))
	}
	if len(repo.createSessionParams) != 0 {
		t.Fatalf("CreateSession calls = %d, want 0", len(repo.createSessionParams))
	}
}

func TestLookupSessionHashesTokenBeforeRepositoryLookup(t *testing.T) {
	repo := &fakeAuthSessionRepository{
		getActiveSessionByHashResult: db.GetActiveSessionByHashRow{ID: "ses-001", UserID: "usr-001"},
	}
	now := fixedSessionNow()
	manager := newTestSessionManager(repo, now)

	got, err := manager.LookupSession(context.Background(), "raw-session-token")
	if err != nil {
		t.Fatalf("LookupSession() error = %v", err)
	}
	if got.ID != "ses-001" {
		t.Fatalf("LookupSession() ID = %q, want ses-001", got.ID)
	}
	if len(repo.getActiveSessionByHashParams) != 1 {
		t.Fatalf("GetActiveSessionByHash calls = %d, want 1", len(repo.getActiveSessionByHashParams))
	}
	arg := repo.getActiveSessionByHashParams[0]
	if arg.SessionHash != HashToken("raw-session-token") {
		t.Fatalf("GetActiveSessionByHash SessionHash = %q, want hash", arg.SessionHash)
	}
	if gotNow := arg.ExpiresAt.Time; !gotNow.Equal(now) {
		t.Fatalf("GetActiveSessionByHash ExpiresAt = %v, want %v", gotNow, now)
	}
}

func TestSessionRejectsSuspendedUserWhenRepositoryFiltersActiveUsers(t *testing.T) {
	repo := &fakeAuthSessionRepository{getActiveSessionByHashErr: pgx.ErrNoRows}
	manager := newTestSessionManager(repo, fixedSessionNow())

	got, err := manager.LookupSession(context.Background(), "raw-session-token")

	if !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("LookupSession() error = %v, want %v", err, pgx.ErrNoRows)
	}
	if got != (db.GetActiveSessionByHashRow{}) {
		t.Fatalf("LookupSession() row = %+v, want zero value", got)
	}
	if len(repo.getActiveSessionByHashParams) != 1 {
		t.Fatalf("GetActiveSessionByHash calls = %d, want 1", len(repo.getActiveSessionByHashParams))
	}
}

func TestRevokeSessionHashesTokenBeforeRepositoryRevoke(t *testing.T) {
	repo := &fakeAuthSessionRepository{}
	now := fixedSessionNow()
	manager := newTestSessionManager(repo, now)

	if err := manager.RevokeSession(context.Background(), "raw-session-token"); err != nil {
		t.Fatalf("RevokeSession() error = %v", err)
	}

	if len(repo.revokeSessionByHashParams) != 1 {
		t.Fatalf("RevokeSessionByHash calls = %d, want 1", len(repo.revokeSessionByHashParams))
	}
	arg := repo.revokeSessionByHashParams[0]
	if arg.SessionHash != HashToken("raw-session-token") {
		t.Fatalf("RevokeSessionByHash SessionHash = %q, want hash", arg.SessionHash)
	}
	if got := arg.RevokedAt.Time; !got.Equal(now) {
		t.Fatalf("RevokeSessionByHash RevokedAt = %v, want %v", got, now)
	}
}

func newTestSessionManager(repo *fakeAuthSessionRepository, now time.Time) *SessionManager {
	ids := map[string]int{}
	return &SessionManager{
		Config: Config{AllowedDomain: "clare.ai", SessionCookieName: "cc_session", SessionTTLHours: 24},
		Repo:   repo,
		Now: func() time.Time {
			return now
		},
		NewID: func(prefix string) string {
			ids[prefix]++
			return prefix + "-" + map[string]string{
				"usr": "001",
				"ra":  "002",
				"ses": "003",
			}[prefix]
		},
	}
}

func fixedSessionNow() time.Time {
	return time.Date(2026, 5, 11, 9, 30, 0, 0, time.UTC)
}
