package policy

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/wati/config-center/apps/api/internal/authruntime"
	"github.com/wati/config-center/apps/api/internal/repository"
	"github.com/wati/config-center/apps/api/internal/repository/db"
	"github.com/wati/config-center/apps/api/internal/svc"
	"github.com/wati/config-center/apps/api/internal/types"
)

func TestEvaluatePolicyDeniesScopedActionWhenActorHasNoAssignments(t *testing.T) {
	logic := NewEvaluatePolicyLogic(context.Background(), testPolicyServiceContext(policyTestContext{
		role: "sre",
		registry: &fakePolicyRegistryRepository{
			service:     db.Service{ID: "svc-001", Name: "whatsapp_inbox"},
			environment: db.Environment{ID: "env-001", ServiceID: "svc-001", Name: "prod", Stage: "prod"},
		},
		users: &fakePolicyUserRepository{},
	}))

	resp, err := logic.EvaluatePolicy(authedPolicyRequest(), &types.PolicyEvaluateRequest{
		Action:      "restore",
		Service:     "whatsapp_inbox",
		Environment: "prod",
	})
	if err != nil {
		t.Fatalf("EvaluatePolicy() error = %v", err)
	}
	if resp.Decision != "denied" {
		t.Fatalf("Decision = %q, want denied", resp.Decision)
	}
	if resp.ActorRole != "sre" {
		t.Fatalf("ActorRole = %q, want sre", resp.ActorRole)
	}
}

func TestEvaluatePolicyUsesGlobalAssignmentForScopeAndSelectedRole(t *testing.T) {
	logic := NewEvaluatePolicyLogic(context.Background(), testPolicyServiceContext(policyTestContext{
		role: "dev",
		registry: &fakePolicyRegistryRepository{
			service:     db.Service{ID: "svc-001", Name: "whatsapp_inbox"},
			environment: db.Environment{ID: "env-001", ServiceID: "svc-001", Name: "prod", Stage: "prod"},
		},
		users: &fakePolicyUserRepository{roles: []db.RoleAssignment{
			globalRoleAssignment("usr-actor", "sre"),
		}},
	}))

	resp, err := logic.EvaluatePolicy(authedPolicyRequest(), &types.PolicyEvaluateRequest{
		Action:      "restore",
		Service:     "whatsapp_inbox",
		Environment: "prod",
	})
	if err != nil {
		t.Fatalf("EvaluatePolicy() error = %v", err)
	}
	if resp.Decision != "allowed" {
		t.Fatalf("Decision = %q, want allowed", resp.Decision)
	}
	if resp.ActorRole != "sre" {
		t.Fatalf("ActorRole = %q, want selected global assignment role sre", resp.ActorRole)
	}
}

func TestEvaluatePolicyUsesRegistryEnvironmentContext(t *testing.T) {
	logic := NewEvaluatePolicyLogic(context.Background(), testPolicyServiceContext(policyTestContext{
		role: "qa",
		registry: &fakePolicyRegistryRepository{
			service: db.Service{ID: "svc-001", Name: "whatsapp_inbox"},
			environment: db.Environment{
				ID:              "env-001",
				ServiceID:       "svc-001",
				Name:            "mt-dev-analytics",
				Stage:           "dev",
				IsQaEnvironment: true,
			},
		},
		users: &fakePolicyUserRepository{roles: []db.RoleAssignment{
			serviceEnvironmentRoleAssignment("usr-actor", "qa", "whatsapp_inbox", "mt-dev-analytics"),
		}},
	}))

	resp, err := logic.EvaluatePolicy(authedPolicyRequest(), &types.PolicyEvaluateRequest{
		Action:      "edit_fragment",
		Service:     "whatsapp_inbox",
		Environment: "mt-dev-analytics",
	})
	if err != nil {
		t.Fatalf("EvaluatePolicy() error = %v", err)
	}
	if resp.Decision != "request_required" {
		t.Fatalf("Decision = %q, want request_required", resp.Decision)
	}
	if resp.ActorRole != "qa" {
		t.Fatalf("ActorRole = %q, want qa", resp.ActorRole)
	}
	if resp.ApprovalRule != "qa_dev_requires_sre" {
		t.Fatalf("ApprovalRule = %q, want qa_dev_requires_sre", resp.ApprovalRule)
	}
}

func TestEvaluatePolicyDeniesWhenActorHasNoScopeAccess(t *testing.T) {
	logic := NewEvaluatePolicyLogic(context.Background(), testPolicyServiceContext(policyTestContext{
		role: "sre",
		registry: &fakePolicyRegistryRepository{
			service:     db.Service{ID: "svc-001", Name: "whatsapp_inbox"},
			environment: db.Environment{ID: "env-001", ServiceID: "svc-001", Name: "prod", Stage: "prod"},
		},
		users: &fakePolicyUserRepository{roles: []db.RoleAssignment{
			serviceRoleAssignment("usr-actor", "sre", "billing_api"),
		}},
	}))

	resp, err := logic.EvaluatePolicy(authedPolicyRequest(), &types.PolicyEvaluateRequest{
		Action:      "restore",
		Service:     "whatsapp_inbox",
		Environment: "prod",
	})
	if err != nil {
		t.Fatalf("EvaluatePolicy() error = %v", err)
	}
	if resp.Decision != "denied" {
		t.Fatalf("Decision = %q, want denied", resp.Decision)
	}
}

func TestEvaluatePolicyRequiresSession(t *testing.T) {
	logic := NewEvaluatePolicyLogic(context.Background(), testPolicyServiceContext(policyTestContext{
		role: "sre",
		registry: &fakePolicyRegistryRepository{
			service:     db.Service{ID: "svc-001", Name: "whatsapp_inbox"},
			environment: db.Environment{ID: "env-001", ServiceID: "svc-001", Name: "prod", Stage: "prod"},
		},
		users: &fakePolicyUserRepository{roles: []db.RoleAssignment{
			globalRoleAssignment("usr-actor", "sre"),
		}},
	}))

	_, err := logic.EvaluatePolicy(httptest.NewRequest(http.MethodPost, "/api/v1/policy/evaluate", nil), &types.PolicyEvaluateRequest{
		Action:      "restore",
		Service:     "whatsapp_inbox",
		Environment: "prod",
	})
	if !errors.Is(err, ErrUnauthenticated) {
		t.Fatalf("EvaluatePolicy() error = %v, want %v", err, ErrUnauthenticated)
	}
}

type policyTestContext struct {
	role     string
	status   string
	registry repository.RegistryRepository
	users    repository.UserRepository
}

func testPolicyServiceContext(ctx policyTestContext) *svc.ServiceContext {
	status := ctx.status
	if status == "" {
		status = "active"
	}
	authRepo := &fakePolicyAuthSessionRepository{activeSession: db.GetActiveSessionByHashRow{
		ID:             "ses-001",
		UserID:         "usr-actor",
		CsrfSecretHash: "csrf-secret-hash",
		ExpiresAt:      pgtype.Timestamptz{Time: time.Date(2026, 5, 12, 10, 0, 0, 0, time.UTC), Valid: true},
		Email:          "actor@example.test",
		DisplayName:    "Actor User",
		Role:           ctx.role,
		Status:         status,
	}}
	repos := fakePolicyRepositories{
		auth:     authRepo,
		registry: ctx.registry,
		users:    ctx.users,
	}
	return &svc.ServiceContext{
		Repositories: repos,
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

func authedPolicyRequest() *http.Request {
	req := httptest.NewRequest(http.MethodPost, "/api/v1/policy/evaluate", nil)
	req.AddCookie(&http.Cookie{Name: "cc_session", Value: "raw-session-token"})
	return req
}

func globalRoleAssignment(userID string, role string) db.RoleAssignment {
	return db.RoleAssignment{ID: "ra-global", UserID: userID, Role: role, ScopeType: "global"}
}

func serviceRoleAssignment(userID string, role string, service string) db.RoleAssignment {
	return db.RoleAssignment{
		ID:          "ra-service",
		UserID:      userID,
		Role:        role,
		ScopeType:   "service",
		ServiceName: pgtype.Text{String: service, Valid: true},
	}
}

func serviceEnvironmentRoleAssignment(userID string, role string, service string, environment string) db.RoleAssignment {
	return db.RoleAssignment{
		ID:              "ra-service-env",
		UserID:          userID,
		Role:            role,
		ScopeType:       "service_environment",
		ServiceName:     pgtype.Text{String: service, Valid: true},
		EnvironmentName: pgtype.Text{String: environment, Valid: true},
	}
}

type fakePolicyRepositories struct {
	auth     repository.AuthSessionRepository
	registry repository.RegistryRepository
	users    repository.UserRepository
}

func (f fakePolicyRepositories) AuthSessions() repository.AuthSessionRepository { return f.auth }
func (f fakePolicyRepositories) Registry() repository.RegistryRepository        { return f.registry }
func (f fakePolicyRepositories) Requests() repository.RequestRepository         { return nil }
func (f fakePolicyRepositories) SecretViews() repository.SecretViewRepository   { return nil }
func (f fakePolicyRepositories) Audit() repository.AuditRepository              { return nil }
func (f fakePolicyRepositories) Versions() repository.VersionRepository         { return nil }
func (f fakePolicyRepositories) RestoreJobs() repository.RestoreRepository      { return nil }
func (f fakePolicyRepositories) Users() repository.UserRepository               { return f.users }

type fakePolicyAuthSessionRepository struct {
	activeSession db.GetActiveSessionByHashRow
	sessionErr    error
}

var _ repository.AuthSessionRepository = (*fakePolicyAuthSessionRepository)(nil)

func (f *fakePolicyAuthSessionRepository) GetUserByEmail(context.Context, string) (db.User, error) {
	return db.User{}, nil
}

func (f *fakePolicyAuthSessionRepository) UpsertGoogleUser(context.Context, db.UpsertGoogleUserParams) (db.User, error) {
	return db.User{}, nil
}

func (f *fakePolicyAuthSessionRepository) CreateRoleAssignment(context.Context, db.CreateRoleAssignmentParams) (db.RoleAssignment, error) {
	return db.RoleAssignment{}, nil
}

func (f *fakePolicyAuthSessionRepository) ListActiveRoleAssignmentsByUser(context.Context, string) ([]db.RoleAssignment, error) {
	return nil, nil
}

func (f *fakePolicyAuthSessionRepository) CreateSession(context.Context, db.CreateSessionParams) (db.Session, error) {
	return db.Session{}, nil
}

func (f *fakePolicyAuthSessionRepository) GetActiveSessionByHash(context.Context, db.GetActiveSessionByHashParams) (db.GetActiveSessionByHashRow, error) {
	if f.sessionErr != nil {
		return db.GetActiveSessionByHashRow{}, f.sessionErr
	}
	if f.activeSession.ID == "" {
		return db.GetActiveSessionByHashRow{}, pgx.ErrNoRows
	}
	return f.activeSession, nil
}

func (f *fakePolicyAuthSessionRepository) TouchSessionLastSeen(context.Context, db.TouchSessionLastSeenParams) error {
	return nil
}

func (f *fakePolicyAuthSessionRepository) RevokeSessionByHash(context.Context, db.RevokeSessionByHashParams) error {
	return nil
}

type fakePolicyRegistryRepository struct {
	service        db.Service
	serviceErr     error
	environment    db.Environment
	environmentErr error
}

var _ repository.RegistryRepository = (*fakePolicyRegistryRepository)(nil)

func (f *fakePolicyRegistryRepository) ListActiveServices(context.Context) ([]db.Service, error) {
	return nil, nil
}

func (f *fakePolicyRegistryRepository) GetActiveServiceByName(context.Context, string) (db.Service, error) {
	if f.serviceErr != nil {
		return db.Service{}, f.serviceErr
	}
	if f.service.ID == "" {
		return db.Service{}, pgx.ErrNoRows
	}
	return f.service, nil
}

func (f *fakePolicyRegistryRepository) ListActiveEnvironmentsByService(context.Context, string) ([]db.Environment, error) {
	return nil, nil
}

func (f *fakePolicyRegistryRepository) GetActiveEnvironmentByName(context.Context, db.GetActiveEnvironmentByNameParams) (db.Environment, error) {
	if f.environmentErr != nil {
		return db.Environment{}, f.environmentErr
	}
	if f.environment.ID == "" {
		return db.Environment{}, pgx.ErrNoRows
	}
	return f.environment, nil
}

func (f *fakePolicyRegistryRepository) ListActiveSourcesByScope(context.Context, db.ListActiveSourcesByScopeParams) ([]db.Source, error) {
	return nil, nil
}

func (f *fakePolicyRegistryRepository) GetActiveSourceByID(context.Context, string) (db.Source, error) {
	return db.Source{}, nil
}

func (f *fakePolicyRegistryRepository) ListFragmentsBySource(context.Context, string) ([]db.Fragment, error) {
	return nil, nil
}

func (f *fakePolicyRegistryRepository) GetFragmentByID(context.Context, string) (db.Fragment, error) {
	return db.Fragment{}, nil
}

type fakePolicyUserRepository struct {
	roles []db.RoleAssignment
	err   error
}

var _ repository.UserRepository = (*fakePolicyUserRepository)(nil)

func (f *fakePolicyUserRepository) ListUsers(context.Context) ([]db.User, error) {
	return nil, nil
}

func (f *fakePolicyUserRepository) GetUserByID(context.Context, string) (db.User, error) {
	return db.User{}, nil
}

func (f *fakePolicyUserRepository) UpdateUserProfileAndStatus(context.Context, db.UpdateUserProfileAndStatusParams) (db.User, error) {
	return db.User{}, nil
}

func (f *fakePolicyUserRepository) UpdateUserProfileAndStatusWithAudit(context.Context, repository.UpdateUserProfileAndStatusWithAuditParams) (db.User, error) {
	return db.User{}, nil
}

func (f *fakePolicyUserRepository) ListActiveRoleAssignmentsForUser(context.Context, string) ([]db.RoleAssignment, error) {
	if f.err != nil {
		return nil, f.err
	}
	return f.roles, nil
}

func (f *fakePolicyUserRepository) RevokeActiveRoleAssignmentsForUser(context.Context, db.RevokeActiveRoleAssignmentsForUserParams) error {
	return nil
}

func (f *fakePolicyUserRepository) CreateRoleAssignment(context.Context, db.CreateRoleAssignmentParams) (db.RoleAssignment, error) {
	return db.RoleAssignment{}, nil
}

func (f *fakePolicyUserRepository) ReplaceUserRoleAssignments(context.Context, repository.ReplaceUserRoleAssignmentsParams) ([]db.RoleAssignment, error) {
	return nil, nil
}
