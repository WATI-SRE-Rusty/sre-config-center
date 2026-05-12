package secretviews

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/wati/config-center/apps/api/internal/adapter"
	"github.com/wati/config-center/apps/api/internal/authruntime"
	logicsecretviews "github.com/wati/config-center/apps/api/internal/logic/secretviews"
	"github.com/wati/config-center/apps/api/internal/repository"
	"github.com/wati/config-center/apps/api/internal/repository/db"
	"github.com/wati/config-center/apps/api/internal/svc"
	"github.com/wati/config-center/apps/api/internal/types"
	"github.com/zeromicro/go-zero/rest/pathvar"
)

func TestConsumeSecretViewReturnsPlaintextWithNoStoreHeaders(t *testing.T) {
	fixedNow := time.Date(2024, 1, 1, 10, 0, 0, 0, time.UTC)
	oldNow := logicsecretviews.NowForTest(fixedNow)
	defer oldNow()

	secretViews := &fakeSecretViewRepository{grant: approvedGrant(fixedNow)}
	handler := ConsumeSecretViewHandler(testServiceContext(secretViews, adapter.NewRegistry(map[string]adapter.Connector{
		"secret_manager": &adapter.MemoryConnector{Secrets: map[string]string{"src-secret/frag-secret": "plain-secret-value"}},
	})))
	req := httptest.NewRequest(http.MethodPost, "/api/v1/secret-views/sv-001/consume", bytes.NewBufferString(`{"secretViewId":"sv-001","token":"raw-token"}`))
	req.Header.Set("Content-Type", "application/json")
	req.AddCookie(&http.Cookie{Name: "cc_session", Value: "test-token"})
	req = pathvar.WithVars(req, map[string]string{"secretViewId": "sv-001"})
	rec := httptest.NewRecorder()

	handler(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d body=%s, want 200", rec.Code, rec.Body.String())
	}
	if rec.Header().Get("Cache-Control") != "no-store" || rec.Header().Get("Pragma") != "no-cache" {
		t.Fatalf("cache headers = %q/%q, want no-store/no-cache", rec.Header().Get("Cache-Control"), rec.Header().Get("Pragma"))
	}
	var got types.SecretViewConsumeResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("response json: %v", err)
	}
	if got.Value != "plain-secret-value" {
		t.Fatalf("value = %q, want plaintext only in response", got.Value)
	}
	if len(secretViews.consumed) != 1 || secretViews.consumed[0].ID != "sv-001" {
		t.Fatalf("consumed = %+v, want one consume", secretViews.consumed)
	}
}

func TestConsumeSecretViewRejectsConsumedGrant(t *testing.T) {
	fixedNow := time.Date(2024, 1, 1, 10, 0, 0, 0, time.UTC)
	oldNow := logicsecretviews.NowForTest(fixedNow)
	defer oldNow()

	grant := approvedGrant(fixedNow)
	grant.Status = "consumed"
	secretViews := &fakeSecretViewRepository{grant: grant}
	handler := ConsumeSecretViewHandler(testServiceContext(secretViews, adapter.NewRegistry(map[string]adapter.Connector{
		"secret_manager": &adapter.MemoryConnector{Secrets: map[string]string{"src-secret/frag-secret": "plain-secret-value"}},
	})))
	req := httptest.NewRequest(http.MethodPost, "/api/v1/secret-views/sv-001/consume", bytes.NewBufferString(`{"secretViewId":"sv-001","token":"raw-token"}`))
	req.Header.Set("Content-Type", "application/json")
	req.AddCookie(&http.Cookie{Name: "cc_session", Value: "test-token"})
	req = pathvar.WithVars(req, map[string]string{"secretViewId": "sv-001"})
	rec := httptest.NewRecorder()

	handler(rec, req)

	if rec.Code != http.StatusConflict {
		t.Fatalf("status = %d body=%s, want 409", rec.Code, rec.Body.String())
	}
}

func TestConsumeSecretViewErrorMapping(t *testing.T) {
	fixedNow := time.Date(2024, 1, 1, 10, 0, 0, 0, time.UTC)
	oldNow := logicsecretviews.NowForTest(fixedNow)
	defer oldNow()

	tests := []struct {
		name      string
		token     string
		grant     db.SecretView
		readers   *adapter.Registry
		wantCode  int
		wantError string
	}{
		{
			name:      "invalid token",
			token:     "wrong-token",
			grant:     approvedGrant(fixedNow),
			readers:   secretReaders(nil),
			wantCode:  http.StatusNotFound,
			wantError: "not_found",
		},
		{
			name:  "expired grant",
			token: "raw-token",
			grant: func() db.SecretView {
				grant := approvedGrant(fixedNow)
				grant.ExpiresAt = pgtype.Timestamptz{Time: fixedNow.Add(-time.Minute), Valid: true}
				return grant
			}(),
			readers:   secretReaders(nil),
			wantCode:  http.StatusGone,
			wantError: "secret_view_expired",
		},
		{
			name:  "wrong viewer",
			token: "raw-token",
			grant: func() db.SecretView {
				grant := approvedGrant(fixedNow)
				grant.ViewerID = "usr-other"
				return grant
			}(),
			readers:   secretReaders(nil),
			wantCode:  http.StatusForbidden,
			wantError: "permission_denied",
		},
		{
			name:      "missing adapter",
			token:     "raw-token",
			grant:     approvedGrant(fixedNow),
			readers:   nil,
			wantCode:  http.StatusServiceUnavailable,
			wantError: "source_unavailable",
		},
		{
			name:      "adapter failure",
			token:     "raw-token",
			grant:     approvedGrant(fixedNow),
			readers:   secretReaders(errors.New("resolve failed")),
			wantCode:  http.StatusServiceUnavailable,
			wantError: "source_unavailable",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			handler := ConsumeSecretViewHandler(testServiceContext(&fakeSecretViewRepository{grant: tt.grant}, tt.readers))
			req := secretViewRequest(tt.token)
			rec := httptest.NewRecorder()

			handler(rec, req)

			if rec.Code != tt.wantCode {
				t.Fatalf("status = %d body=%s, want %d", rec.Code, rec.Body.String(), tt.wantCode)
			}
			var got types.ErrorResponse
			if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
				t.Fatalf("error response json: %v", err)
			}
			if got.Error.Code != tt.wantError {
				t.Fatalf("error code = %q, want %q", got.Error.Code, tt.wantError)
			}
		})
	}
}

type fakeRepositories struct {
	auth        repository.AuthSessionRepository
	registry    repository.RegistryRepository
	secretViews repository.SecretViewRepository
	audit       repository.AuditRepository
}

func (f fakeRepositories) AuthSessions() repository.AuthSessionRepository { return f.auth }
func (f fakeRepositories) Registry() repository.RegistryRepository        { return f.registry }
func (f fakeRepositories) Requests() repository.RequestRepository         { return nil }
func (f fakeRepositories) SecretViews() repository.SecretViewRepository   { return f.secretViews }
func (f fakeRepositories) Audit() repository.AuditRepository              { return f.audit }
func (f fakeRepositories) Versions() repository.VersionRepository         { return nil }
func (f fakeRepositories) RestoreJobs() repository.RestoreRepository      { return nil }
func (f fakeRepositories) Users() repository.UserRepository               { return nil }

type fakeAuthSessionRepository struct{}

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
	return db.GetActiveSessionByHashRow{
		ID:             "ses-001",
		UserID:         "usr-viewer",
		Email:          "viewer@example.test",
		Role:           "dev",
		Status:         "active",
		SessionHash:    authruntime.HashToken("test-token"),
		CsrfSecretHash: authruntime.HashToken("csrf-secret"),
		ExpiresAt:      pgtype.Timestamptz{Time: time.Now().Add(time.Hour), Valid: true},
	}, nil
}
func (f *fakeAuthSessionRepository) TouchSessionLastSeen(context.Context, db.TouchSessionLastSeenParams) error {
	return nil
}
func (f *fakeAuthSessionRepository) RevokeSessionByHash(context.Context, db.RevokeSessionByHashParams) error {
	return nil
}

type fakeRegistryRepository struct{}

var _ repository.RegistryRepository = (*fakeRegistryRepository)(nil)

func (f *fakeRegistryRepository) ListActiveServices(context.Context) ([]db.Service, error) {
	return nil, nil
}
func (f *fakeRegistryRepository) GetActiveServiceByName(context.Context, string) (db.Service, error) {
	return db.Service{}, pgx.ErrNoRows
}
func (f *fakeRegistryRepository) ListActiveEnvironmentsByService(context.Context, string) ([]db.Environment, error) {
	return nil, nil
}
func (f *fakeRegistryRepository) GetActiveEnvironmentByName(context.Context, db.GetActiveEnvironmentByNameParams) (db.Environment, error) {
	return db.Environment{}, pgx.ErrNoRows
}
func (f *fakeRegistryRepository) ListActiveSourcesByScope(context.Context, db.ListActiveSourcesByScopeParams) ([]db.Source, error) {
	return nil, nil
}
func (f *fakeRegistryRepository) GetActiveSourceByID(context.Context, string) (db.Source, error) {
	return db.Source{ID: "src-secret", SourceType: "secret_manager", NativeRef: []byte(`{"name":"native"}`), Status: "active"}, nil
}
func (f *fakeRegistryRepository) ListFragmentsBySource(context.Context, string) ([]db.Fragment, error) {
	return nil, nil
}
func (f *fakeRegistryRepository) GetFragmentByID(context.Context, string) (db.Fragment, error) {
	return db.Fragment{ID: "frag-secret", SourceID: "src-secret", FragmentKey: "secret", Selector: []byte(`{"field":"value"}`)}, nil
}

type fakeSecretViewRepository struct {
	grant    db.SecretView
	consumed []db.MarkSecretViewConsumedParams
}

var _ repository.SecretViewRepository = (*fakeSecretViewRepository)(nil)

func (f *fakeSecretViewRepository) CreateSecretView(context.Context, db.CreateSecretViewParams) (db.SecretView, error) {
	return db.SecretView{}, nil
}
func (f *fakeSecretViewRepository) GetSecretViewByID(context.Context, string) (db.SecretView, error) {
	if f.grant.ID == "" {
		return db.SecretView{}, pgx.ErrNoRows
	}
	return f.grant, nil
}
func (f *fakeSecretViewRepository) GetApprovedSecretViewForConsume(ctx context.Context, arg db.GetApprovedSecretViewForConsumeParams) (db.SecretView, error) {
	if f.grant.ID == arg.ID && f.grant.SingleUseTokenHash == arg.SingleUseTokenHash && f.grant.Status == "approved" && f.grant.ExpiresAt.Time.After(arg.ExpiresAt.Time) {
		return f.grant, nil
	}
	return db.SecretView{}, pgx.ErrNoRows
}
func (f *fakeSecretViewRepository) MarkSecretViewConsumed(ctx context.Context, arg db.MarkSecretViewConsumedParams) (db.SecretView, error) {
	if f.grant.Status != "approved" {
		return db.SecretView{}, pgx.ErrNoRows
	}
	f.consumed = append(f.consumed, arg)
	f.grant.Status = "consumed"
	f.grant.ConsumedAt = arg.ConsumedAt
	return f.grant, nil
}
func (f *fakeSecretViewRepository) UpdateSecretViewStatus(context.Context, db.UpdateSecretViewStatusParams) (db.SecretView, error) {
	return db.SecretView{}, nil
}

type fakeAuditRepository struct{}

var _ repository.AuditRepository = (*fakeAuditRepository)(nil)

func (f *fakeAuditRepository) CreateAuditEvent(context.Context, db.CreateAuditEventParams) (db.AuditEvent, error) {
	return db.AuditEvent{}, nil
}
func (f *fakeAuditRepository) ListAuditEventsForRequest(context.Context, pgtype.Text) ([]db.AuditEvent, error) {
	return nil, nil
}

func testServiceContext(secretViews repository.SecretViewRepository, readers *adapter.Registry) *svc.ServiceContext {
	authRepo := &fakeAuthSessionRepository{}
	return &svc.ServiceContext{
		Repositories: fakeRepositories{
			auth:        authRepo,
			registry:    &fakeRegistryRepository{},
			secretViews: secretViews,
			audit:       &fakeAuditRepository{},
		},
		Auth: &authruntime.Runtime{
			Config: authruntime.Config{Enabled: true, SessionCookieName: "cc_session", SessionTTLHours: 24},
			Sessions: &authruntime.SessionManager{
				Config: authruntime.Config{SessionCookieName: "cc_session", SessionTTLHours: 24},
				Repo:   authRepo,
			},
		},
		SourceReaders: readers,
	}
}

func approvedGrant(now time.Time) db.SecretView {
	return db.SecretView{
		ID:                 "sv-001",
		RequestID:          "req-001",
		SourceID:           "src-secret",
		FragmentID:         pgtype.Text{String: "frag-secret", Valid: true},
		SecretRef:          []byte(`{"name":"secret"}`),
		ViewerID:           "usr-viewer",
		Status:             "approved",
		SingleUseTokenHash: authruntime.HashToken("raw-token"),
		ExpiresAt:          pgtype.Timestamptz{Time: now.Add(15 * time.Minute), Valid: true},
		CreatedAt:          pgtype.Timestamptz{Time: now, Valid: true},
	}
}

func secretReaders(resolveErr error) *adapter.Registry {
	return adapter.NewRegistry(map[string]adapter.Connector{
		"secret_manager": &adapter.MemoryConnector{
			Secrets:          map[string]string{"src-secret/frag-secret": "plain-secret-value"},
			ResolveSecretErr: resolveErr,
		},
	})
}

func secretViewRequest(token string) *http.Request {
	req := httptest.NewRequest(http.MethodPost, "/api/v1/secret-views/sv-001/consume", bytes.NewBufferString(`{"token":"`+token+`"}`))
	req.Header.Set("Content-Type", "application/json")
	req.AddCookie(&http.Cookie{Name: "cc_session", Value: "test-token"})
	return pathvar.WithVars(req, map[string]string{"secretViewId": "sv-001"})
}
