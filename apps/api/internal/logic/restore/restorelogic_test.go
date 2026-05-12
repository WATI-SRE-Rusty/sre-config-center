package restore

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

func TestCreateRestoreRequestCreatesRequestAndJobAtomically(t *testing.T) {
	withDeterministicRestoreClock(t)
	restoreRepo := &fakeRestoreRepository{}
	logic := NewCreateRestoreRequestLogic(context.Background(), testRestoreServiceContext("tl", []db.RoleAssignment{
		restoreScopedRole("tl", "whatsapp_inbox", "mt-dev"),
	}, &fakeRequestRepository{}, restoreRepo))

	got, err := logic.CreateRestoreRequest(authedRestoreRequest(), &types.RestoreRequestBody{
		Service:         "whatsapp_inbox",
		Environment:     "mt-dev",
		SourceId:        "src-env",
		FromVersionId:   "sv-from",
		TargetVersionId: "sv-target",
		Reason:          "roll back bad config",
		IdempotencyKey:  "restore-001",
	})

	if err != nil {
		t.Fatalf("CreateRestoreRequest() error = %v", err)
	}
	if got.Request.Id != "req-fixed" || got.Request.Status != "draft" {
		t.Fatalf("response request = %+v, want draft req-fixed", got.Request)
	}
	if len(restoreRepo.compositeCreates) != 1 {
		t.Fatalf("composite creates = %d, want 1", len(restoreRepo.compositeCreates))
	}
	arg := restoreRepo.compositeCreates[0]
	if arg.Request.Type != "restore" || arg.Request.RequesterID != "usr-actor" || arg.Request.RequesterRole != "tl" {
		t.Fatalf("request params = %+v, want restore draft by tl", arg.Request)
	}
	if arg.Request.RequiredApproverRole.String != "sre" || arg.Request.ApprovalRule.String != "restore_requires_sre" {
		t.Fatalf("approval params = role:%+v rule:%+v, want SRE restore approval", arg.Request.RequiredApproverRole, arg.Request.ApprovalRule)
	}
	if string(arg.Request.RedactedPayload) != `{"from_version_id":"sv-from","target_version_id":"sv-target"}` {
		t.Fatalf("redacted payload = %s, want restore metadata", arg.Request.RedactedPayload)
	}
	if arg.Step.StepName != "request.created" || arg.AuditEvent.Action != "request.created" {
		t.Fatalf("step/audit = %+v / %+v, want request.created side effects", arg.Step, arg.AuditEvent)
	}
	if arg.RestoreJob.ID != "restore_job_req-fixed" || arg.RestoreJob.RequestID != "req-fixed" || arg.RestoreJob.FromVersionID != "sv-from" || arg.RestoreJob.TargetVersionID.String != "sv-target" {
		t.Fatalf("restore job params = %+v, want job linked to request and versions", arg.RestoreJob)
	}
	if len(restoreRepo.createJobCalls) != 0 {
		t.Fatalf("CreateRestoreJob calls = %d, want none outside composite transaction", len(restoreRepo.createJobCalls))
	}
}

func TestCreateRestoreRequestReturnsExistingIdempotentRequestWithJob(t *testing.T) {
	requestRepo := &fakeRequestRepository{idempotentRequest: restoreRequestRow("req-existing", "draft", "tl")}
	restoreRepo := &fakeRestoreRepository{job: db.RestoreJob{ID: "restore_job_req-existing", RequestID: "req-existing"}}
	logic := NewCreateRestoreRequestLogic(context.Background(), testRestoreServiceContext("tl", []db.RoleAssignment{
		restoreScopedRole("tl", "whatsapp_inbox", "mt-dev"),
	}, requestRepo, restoreRepo))

	got, err := logic.CreateRestoreRequest(authedRestoreRequest(), &types.RestoreRequestBody{
		Service:         "whatsapp_inbox",
		Environment:     "mt-dev",
		SourceId:        "src-env",
		FromVersionId:   "sv-from",
		TargetVersionId: "sv-target",
		Reason:          "same restore",
		IdempotencyKey:  "restore-001",
	})

	if err != nil {
		t.Fatalf("CreateRestoreRequest() error = %v", err)
	}
	if got.Request.Id != "req-existing" {
		t.Fatalf("response id = %q, want existing request", got.Request.Id)
	}
	if len(restoreRepo.compositeCreates) != 0 {
		t.Fatalf("composite creates = %d, want none for idempotent replay", len(restoreRepo.compositeCreates))
	}
	if restoreRepo.getByRequestID != "req-existing" {
		t.Fatalf("GetRestoreJobByRequestID id = %q, want req-existing", restoreRepo.getByRequestID)
	}
}

func TestCreateRestoreRequestRejectsIdempotentRequestWithoutJob(t *testing.T) {
	requestRepo := &fakeRequestRepository{idempotentRequest: restoreRequestRow("req-existing", "draft", "tl")}
	restoreRepo := &fakeRestoreRepository{getErr: pgx.ErrNoRows}
	logic := NewCreateRestoreRequestLogic(context.Background(), testRestoreServiceContext("tl", []db.RoleAssignment{
		restoreScopedRole("tl", "whatsapp_inbox", "mt-dev"),
	}, requestRepo, restoreRepo))

	_, err := logic.CreateRestoreRequest(authedRestoreRequest(), &types.RestoreRequestBody{
		Service:         "whatsapp_inbox",
		Environment:     "mt-dev",
		SourceId:        "src-env",
		FromVersionId:   "sv-from",
		TargetVersionId: "sv-target",
		Reason:          "same restore",
		IdempotencyKey:  "restore-001",
	})

	if !errors.Is(err, ErrRepositoryUnavailable) {
		t.Fatalf("CreateRestoreRequest() error = %v, want %v", err, ErrRepositoryUnavailable)
	}
	if len(restoreRepo.compositeCreates) != 0 {
		t.Fatalf("composite creates = %d, want none when idempotent job is missing", len(restoreRepo.compositeCreates))
	}
}

func TestCreateRestoreRequestRejectsDeniedPolicy(t *testing.T) {
	restoreRepo := &fakeRestoreRepository{}
	logic := NewCreateRestoreRequestLogic(context.Background(), testRestoreServiceContext("dev", nil, &fakeRequestRepository{}, restoreRepo))

	_, err := logic.CreateRestoreRequest(authedRestoreRequest(), &types.RestoreRequestBody{
		Service:         "whatsapp_inbox",
		Environment:     "mt-dev",
		SourceId:        "src-env",
		FromVersionId:   "sv-from",
		TargetVersionId: "sv-target",
		Reason:          "not scoped",
	})

	if !errors.Is(err, ErrPermissionDenied) {
		t.Fatalf("CreateRestoreRequest() error = %v, want %v", err, ErrPermissionDenied)
	}
	if len(restoreRepo.compositeCreates) != 0 {
		t.Fatalf("composite creates = %d, want none for denied policy", len(restoreRepo.compositeCreates))
	}
}

func TestPreviewRestoreReturnsVersionImpactForScopedActor(t *testing.T) {
	logic := NewPreviewRestoreLogic(context.Background(), testRestoreServiceContext("dev", []db.RoleAssignment{
		restoreScopedRole("dev", "whatsapp_inbox", "mt-dev"),
	}, &fakeRequestRepository{}, &fakeRestoreRepository{}))

	got, err := logic.PreviewRestore(authedRestoreRequest(), &types.RestorePreviewRequest{
		SourceId:        "src-env",
		FromVersionId:   "sv-from",
		TargetVersionId: "sv-target",
	})

	if err != nil {
		t.Fatalf("PreviewRestore() error = %v", err)
	}
	if got.SourceId != "src-env" || got.Impact != "restore_will_create_new_current_version" {
		t.Fatalf("PreviewRestore() = %+v, want source restore impact", got)
	}
	if got.FromVersion.Id != "sv-from" || got.TargetVersion.Id != "sv-target" || got.RedactedSummary != `{"LOG_LEVEL":"info"}` {
		t.Fatalf("versions = %+v / %+v summary=%q, want mapped source versions", got.FromVersion, got.TargetVersion, got.RedactedSummary)
	}
}

type fakeRepositories struct {
	auth        repository.AuthSessionRepository
	registry    repository.RegistryRepository
	requests    repository.RequestRepository
	audit       repository.AuditRepository
	versions    repository.VersionRepository
	restoreJobs repository.RestoreRepository
	users       repository.UserRepository
}

func (f fakeRepositories) AuthSessions() repository.AuthSessionRepository { return f.auth }
func (f fakeRepositories) Registry() repository.RegistryRepository        { return f.registry }
func (f fakeRepositories) Requests() repository.RequestRepository         { return f.requests }
func (f fakeRepositories) SecretViews() repository.SecretViewRepository   { return nil }
func (f fakeRepositories) Audit() repository.AuditRepository              { return f.audit }
func (f fakeRepositories) Versions() repository.VersionRepository         { return f.versions }
func (f fakeRepositories) RestoreJobs() repository.RestoreRepository      { return f.restoreJobs }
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
	service     db.Service
	environment db.Environment
	source      db.Source
}

var _ repository.RegistryRepository = (*fakeRegistryRepository)(nil)

func (f *fakeRegistryRepository) ListActiveServices(context.Context) ([]db.Service, error) {
	return []db.Service{f.service}, nil
}
func (f *fakeRegistryRepository) GetActiveServiceByName(ctx context.Context, name string) (db.Service, error) {
	if f.service.Name == name {
		return f.service, nil
	}
	return db.Service{}, pgx.ErrNoRows
}
func (f *fakeRegistryRepository) ListActiveEnvironmentsByService(context.Context, string) ([]db.Environment, error) {
	return []db.Environment{f.environment}, nil
}
func (f *fakeRegistryRepository) GetActiveEnvironmentByName(ctx context.Context, arg db.GetActiveEnvironmentByNameParams) (db.Environment, error) {
	if f.environment.ServiceID == arg.ServiceID && f.environment.Name == arg.Name {
		return f.environment, nil
	}
	return db.Environment{}, pgx.ErrNoRows
}
func (f *fakeRegistryRepository) ListActiveSourcesByScope(context.Context, db.ListActiveSourcesByScopeParams) ([]db.Source, error) {
	return nil, nil
}
func (f *fakeRegistryRepository) GetActiveSourceByID(ctx context.Context, id string) (db.Source, error) {
	if f.source.ID == id {
		return f.source, nil
	}
	return db.Source{}, pgx.ErrNoRows
}
func (f *fakeRegistryRepository) ListFragmentsBySource(context.Context, string) ([]db.Fragment, error) {
	return nil, nil
}
func (f *fakeRegistryRepository) GetFragmentByID(context.Context, string) (db.Fragment, error) {
	return db.Fragment{}, pgx.ErrNoRows
}

type fakeRequestRepository struct {
	idempotentRequest db.Request
}

var _ repository.RequestRepository = (*fakeRequestRepository)(nil)

func (f *fakeRequestRepository) CountExecutingRequestsByScope(context.Context, db.CountExecutingRequestsByScopeParams) (int64, error) {
	return 0, nil
}
func (f *fakeRequestRepository) CreateRequest(context.Context, db.CreateRequestParams) (db.Request, error) {
	return db.Request{}, nil
}
func (f *fakeRequestRepository) GetRequestByID(context.Context, string) (db.Request, error) {
	return db.Request{}, pgx.ErrNoRows
}
func (f *fakeRequestRepository) GetRequestByIdempotencyKey(context.Context, db.GetRequestByIdempotencyKeyParams) (db.Request, error) {
	if f.idempotentRequest.ID != "" {
		return f.idempotentRequest, nil
	}
	return db.Request{}, pgx.ErrNoRows
}
func (f *fakeRequestRepository) ListRecentRequests(context.Context, int32) ([]db.Request, error) {
	return nil, nil
}
func (f *fakeRequestRepository) UpdateRequestStatus(context.Context, db.UpdateRequestStatusParams) (db.Request, error) {
	return db.Request{}, nil
}
func (f *fakeRequestRepository) StartRequestExecution(context.Context, db.StartRequestExecutionParams) (db.Request, error) {
	return db.Request{}, nil
}
func (f *fakeRequestRepository) CreateRequestDecision(context.Context, db.CreateRequestDecisionParams) (db.RequestDecision, error) {
	return db.RequestDecision{}, nil
}
func (f *fakeRequestRepository) CreateRequestStep(context.Context, db.CreateRequestStepParams) (db.RequestStep, error) {
	return db.RequestStep{}, nil
}
func (f *fakeRequestRepository) TransitionWithSecretViewGrant(context.Context, repository.TransitionWithSecretViewGrantParams) (db.Request, db.SecretView, error) {
	return db.Request{}, db.SecretView{}, nil
}

type fakeRestoreRepository struct {
	compositeCreates []repository.CreateRestoreRequestWithJobParams
	createJobCalls   []db.CreateRestoreJobParams
	job              db.RestoreJob
	getByRequestID   string
	getErr           error
}

var _ repository.RestoreRepository = (*fakeRestoreRepository)(nil)

func (f *fakeRestoreRepository) CreateRestoreJob(ctx context.Context, arg db.CreateRestoreJobParams) (db.RestoreJob, error) {
	f.createJobCalls = append(f.createJobCalls, arg)
	return db.RestoreJob{ID: arg.ID, RequestID: arg.RequestID}, nil
}
func (f *fakeRestoreRepository) CreateRestoreRequestWithJob(ctx context.Context, arg repository.CreateRestoreRequestWithJobParams) (db.Request, db.RestoreJob, error) {
	f.compositeCreates = append(f.compositeCreates, arg)
	created := restoreRequestRow(arg.Request.ID, arg.Request.Status, arg.Request.RequesterRole)
	created.RequestNo = arg.Request.RequestNo
	created.Type = arg.Request.Type
	created.ServiceID = arg.Request.ServiceID
	created.EnvironmentID = arg.Request.EnvironmentID
	created.SourceID = arg.Request.SourceID
	created.RequesterID = arg.Request.RequesterID
	created.RequiredApproverRole = arg.Request.RequiredApproverRole
	created.ApprovalRule = arg.Request.ApprovalRule
	return created, db.RestoreJob{ID: arg.RestoreJob.ID, RequestID: arg.RestoreJob.RequestID}, nil
}
func (f *fakeRestoreRepository) GetRestoreJobByRequestID(ctx context.Context, requestID string) (db.RestoreJob, error) {
	f.getByRequestID = requestID
	if f.getErr != nil {
		return db.RestoreJob{}, f.getErr
	}
	if f.job.ID != "" {
		return f.job, nil
	}
	return db.RestoreJob{}, pgx.ErrNoRows
}
func (f *fakeRestoreRepository) UpdateRestoreJobStatus(context.Context, db.UpdateRestoreJobStatusParams) (db.RestoreJob, error) {
	return db.RestoreJob{}, nil
}

type fakeVersionRepository struct {
	versions map[string]db.SourceVersion
}

var _ repository.VersionRepository = (*fakeVersionRepository)(nil)

func (f *fakeVersionRepository) CreateSnapshot(context.Context, db.CreateSnapshotParams) (db.Snapshot, error) {
	return db.Snapshot{}, nil
}
func (f *fakeVersionRepository) CreateSourceVersion(context.Context, db.CreateSourceVersionParams) (db.SourceVersion, error) {
	return db.SourceVersion{}, nil
}
func (f *fakeVersionRepository) GetSourceVersionByID(ctx context.Context, id string) (db.SourceVersion, error) {
	if version, ok := f.versions[id]; ok {
		return version, nil
	}
	return db.SourceVersion{}, pgx.ErrNoRows
}
func (f *fakeVersionRepository) GetLatestSourceVersionForSource(context.Context, string) (db.SourceVersion, error) {
	return db.SourceVersion{}, pgx.ErrNoRows
}
func (f *fakeVersionRepository) ListSourceVersions(context.Context, string) ([]db.SourceVersion, error) {
	return nil, nil
}
func (f *fakeVersionRepository) SetSourceCurrentVersion(context.Context, db.SetSourceCurrentVersionParams) error {
	return nil
}

type fakeAuditRepository struct{}

var _ repository.AuditRepository = (*fakeAuditRepository)(nil)

func (f *fakeAuditRepository) CreateAuditEvent(context.Context, db.CreateAuditEventParams) (db.AuditEvent, error) {
	return db.AuditEvent{}, nil
}
func (f *fakeAuditRepository) ListAuditEventsForRequest(context.Context, pgtype.Text) ([]db.AuditEvent, error) {
	return nil, nil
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

func testRestoreServiceContext(role string, assignments []db.RoleAssignment, requestRepo repository.RequestRepository, restoreRepo repository.RestoreRepository) *svc.ServiceContext {
	authRepo := &fakeAuthSessionRepository{activeSession: restoreActiveSessionRow(role)}
	return &svc.ServiceContext{
		Repositories: fakeRepositories{
			auth:        authRepo,
			registry:    testRestoreRegistry(),
			requests:    requestRepo,
			audit:       &fakeAuditRepository{},
			versions:    testRestoreVersions(),
			restoreJobs: restoreRepo,
			users:       &fakeUserRepository{assignments: assignments},
		},
		Auth: &authruntime.Runtime{
			Config: authruntime.Config{Enabled: true, SessionCookieName: "cc_session", SessionTTLHours: 24},
			Sessions: &authruntime.SessionManager{
				Config: authruntime.Config{SessionCookieName: "cc_session", SessionTTLHours: 24},
				Repo:   authRepo,
			},
		},
	}
}

func testRestoreRegistry() *fakeRegistryRepository {
	return &fakeRegistryRepository{
		service:     db.Service{ID: "svc-001", Name: "whatsapp_inbox", OwnerTeam: "sre", DeploymentType: "cloud_run", Status: "active"},
		environment: db.Environment{ID: "env-001", ServiceID: "svc-001", Name: "mt-dev", Stage: "dev", Status: "active"},
		source:      db.Source{ID: "src-env", ServiceID: "svc-001", EnvironmentID: "env-001", SourceType: "cloud_run_envs", Status: "active"},
	}
}

func testRestoreVersions() *fakeVersionRepository {
	return &fakeVersionRepository{versions: map[string]db.SourceVersion{
		"sv-from":   {ID: "sv-from", SourceID: "src-env", VersionNo: 1, NativeRevision: "rv-001", RedactedSummary: []byte(`{"LOG_LEVEL":"debug"}`), CreatedAt: pgtype.Timestamptz{Time: time.Date(2024, 1, 1, 9, 0, 0, 0, time.UTC), Valid: true}},
		"sv-target": {ID: "sv-target", SourceID: "src-env", VersionNo: 2, NativeRevision: "rv-002", RedactedSummary: []byte(`{"LOG_LEVEL":"info"}`), CreatedAt: pgtype.Timestamptz{Time: time.Date(2024, 1, 1, 10, 0, 0, 0, time.UTC), Valid: true}},
	}}
}

func restoreScopedRole(role string, service string, environment string) db.RoleAssignment {
	return db.RoleAssignment{
		ID:              "ra-001",
		UserID:          "usr-actor",
		Role:            role,
		ScopeType:       "service_environment",
		ServiceName:     pgtype.Text{String: service, Valid: true},
		EnvironmentName: pgtype.Text{String: environment, Valid: true},
	}
}

func restoreRequestRow(id string, status string, role string) db.Request {
	return db.Request{
		ID:            id,
		RequestNo:     "REQ-001",
		Type:          "restore",
		Status:        status,
		ServiceID:     "svc-001",
		EnvironmentID: "env-001",
		SourceID:      "src-env",
		RequesterID:   "usr-actor",
		RequesterRole: role,
	}
}

func restoreActiveSessionRow(role string) db.GetActiveSessionByHashRow {
	return db.GetActiveSessionByHashRow{
		ID:             "ses-001",
		UserID:         "usr-actor",
		Email:          "actor@example.test",
		DisplayName:    "Actor",
		Role:           role,
		Status:         "active",
		SessionHash:    authruntime.HashToken("test-token"),
		CsrfSecretHash: authruntime.HashToken("csrf-secret"),
		ExpiresAt:      pgtype.Timestamptz{Time: time.Now().Add(time.Hour), Valid: true},
	}
}

func authedRestoreRequest() *http.Request {
	req := httptest.NewRequest(http.MethodPost, "/api/v1/restore/requests", nil)
	req.AddCookie(&http.Cookie{Name: "cc_session", Value: "test-token"})
	return req
}

func withDeterministicRestoreClock(t *testing.T) {
	t.Helper()
	fixedNow := time.Date(2024, 1, 1, 10, 0, 0, 0, time.UTC)
	oldNow := now
	oldNewID := newID
	now = func() time.Time { return fixedNow }
	newID = func(prefix string) string { return prefix + "-fixed" }
	t.Cleanup(func() {
		now = oldNow
		newID = oldNewID
	})
}
