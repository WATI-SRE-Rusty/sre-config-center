package requests

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/wati/config-center/apps/api/internal/adapter"
	"github.com/wati/config-center/apps/api/internal/authruntime"
	"github.com/wati/config-center/apps/api/internal/repository"
	"github.com/wati/config-center/apps/api/internal/repository/db"
	"github.com/wati/config-center/apps/api/internal/svc"
	"github.com/wati/config-center/apps/api/internal/types"
)

func TestCreateRequestRequiresAuthenticatedSession(t *testing.T) {
	logic := NewCreateRequestLogic(context.Background(), &svc.ServiceContext{})

	_, err := logic.CreateRequest(httptest.NewRequest(http.MethodPost, "/api/v1/requests", nil), &types.CreateRequestBody{})

	if !errors.Is(err, ErrAuthRuntimeUnavailable) {
		t.Fatalf("CreateRequest() error = %v, want %v", err, ErrAuthRuntimeUnavailable)
	}
}

func TestCreateRequestStoresDraftWithRedactedPayload(t *testing.T) {
	withDeterministicClock(t)
	requestRepo := &fakeRequestRepository{}
	logic := NewCreateRequestLogic(context.Background(), testServiceContext("dev", "active", requestRepo, []db.RoleAssignment{
		scopedRole("dev", "whatsapp_inbox", "mt-dev"),
	}))

	got, err := logic.CreateRequest(authedRequest(http.MethodPost, "/api/v1/requests"), &types.CreateRequestBody{
		Type:                   "change_config",
		Service:                "whatsapp_inbox",
		Environment:            "mt-dev",
		SourceId:               "src-env",
		FragmentId:             "frag-envs",
		ExpectedNativeRevision: "rv-001",
		Reason:                 "change log level",
		IdempotencyKey:         "idem-001",
		RedactedPayload:        `{"LOG_LEVEL":"debug"}`,
		RedactedDiff:           `{"LOG_LEVEL":["info","debug"]}`,
	})

	if err != nil {
		t.Fatalf("CreateRequest() error = %v", err)
	}
	if got.Request.Status != "draft" || got.Request.RequestNo != "REQ-1704103200" {
		t.Fatalf("CreateRequest() = %+v, want draft REQ-1704103200", got.Request)
	}
	if len(requestRepo.created) != 1 {
		t.Fatalf("created requests = %d, want 1", len(requestRepo.created))
	}
	arg := requestRepo.created[0]
	if arg.Status != "draft" || arg.RequesterID != "usr-actor" || arg.RequesterRole != "dev" {
		t.Fatalf("CreateRequest params = %+v, want draft by actor", arg)
	}
	if string(arg.RedactedPayload) != `{"LOG_LEVEL":"debug"}` || string(arg.RedactedDiff) != `{"LOG_LEVEL":["info","debug"]}` {
		t.Fatalf("redacted payload/diff = %s / %s", arg.RedactedPayload, arg.RedactedDiff)
	}
	if !arg.IdempotencyKey.Valid || arg.IdempotencyKey.String != "idem-001" {
		t.Fatalf("idempotency = %+v, want idem-001", arg.IdempotencyKey)
	}
	if len(requestRepo.steps) != 1 || requestRepo.steps[0].StepName != "request.created" {
		t.Fatalf("steps = %+v, want request.created", requestRepo.steps)
	}
}

func TestCreateRequestRejectsDeniedPolicy(t *testing.T) {
	requestRepo := &fakeRequestRepository{}
	logic := NewCreateRequestLogic(context.Background(), testServiceContext("dev", "active", requestRepo, nil))

	_, err := logic.CreateRequest(authedRequest(http.MethodPost, "/api/v1/requests"), &types.CreateRequestBody{
		Type:        "change_config",
		Service:     "whatsapp_inbox",
		Environment: "mt-dev",
		SourceId:    "src-env",
		Reason:      "not scoped",
	})

	if !errors.Is(err, ErrPermissionDenied) {
		t.Fatalf("CreateRequest() error = %v, want %v", err, ErrPermissionDenied)
	}
	if len(requestRepo.created) != 0 {
		t.Fatalf("created requests = %d, want none", len(requestRepo.created))
	}
}

func TestCreateRequestReturnsExistingIdempotentRequest(t *testing.T) {
	requestRepo := &fakeRequestRepository{
		idempotentRequest: testRequestRow("req-existing", "draft", "dev"),
	}
	logic := NewCreateRequestLogic(context.Background(), testServiceContext("dev", "active", requestRepo, []db.RoleAssignment{
		scopedRole("dev", "whatsapp_inbox", "mt-dev"),
	}))

	got, err := logic.CreateRequest(authedRequest(http.MethodPost, "/api/v1/requests"), &types.CreateRequestBody{
		Type:           "change_config",
		Service:        "whatsapp_inbox",
		Environment:    "mt-dev",
		SourceId:       "src-env",
		Reason:         "same operation",
		IdempotencyKey: "idem-001",
	})

	if err != nil {
		t.Fatalf("CreateRequest() error = %v", err)
	}
	if got.Request.Id != "req-existing" {
		t.Fatalf("CreateRequest() id = %q, want existing request", got.Request.Id)
	}
	if len(requestRepo.created) != 0 {
		t.Fatalf("created requests = %d, want none for idempotent replay", len(requestRepo.created))
	}
}

func TestSubmitRequestMovesDevRequestToPendingApproval(t *testing.T) {
	withDeterministicClock(t)
	requestRepo := &fakeRequestRepository{request: testRequestRow("req-001", "draft", "dev")}
	logic := NewSubmitRequestLogic(context.Background(), testServiceContext("dev", "active", requestRepo, []db.RoleAssignment{
		scopedRole("dev", "whatsapp_inbox", "mt-dev"),
	}))

	got, err := logic.SubmitRequest(authedRequest(http.MethodPost, "/api/v1/requests/req-001/submit"), &types.RequestPath{RequestId: "req-001"})

	if err != nil {
		t.Fatalf("SubmitRequest() error = %v", err)
	}
	if got.Request.Status != "pending_approval" {
		t.Fatalf("SubmitRequest() status = %q, want pending_approval", got.Request.Status)
	}
	if len(requestRepo.updates) != 1 || requestRepo.updates[0].Status != "pending_approval" || !requestRepo.updates[0].SubmittedAt.Valid {
		t.Fatalf("updates = %+v, want pending approval with submitted_at", requestRepo.updates)
	}
	if len(requestRepo.decisions) != 0 {
		t.Fatalf("decisions = %+v, want none for pending approval", requestRepo.decisions)
	}
}

func TestSubmitRequestDirectApprovesElevatedActor(t *testing.T) {
	withDeterministicClock(t)
	requestRepo := &fakeRequestRepository{request: testRequestRow("req-001", "draft", "tl")}
	logic := NewSubmitRequestLogic(context.Background(), testServiceContext("tl", "active", requestRepo, []db.RoleAssignment{
		scopedRole("tl", "whatsapp_inbox", "mt-dev"),
	}))

	got, err := logic.SubmitRequest(authedRequest(http.MethodPost, "/api/v1/requests/req-001/submit"), &types.RequestPath{RequestId: "req-001"})

	if err != nil {
		t.Fatalf("SubmitRequest() error = %v", err)
	}
	if got.Request.Status != "approved" {
		t.Fatalf("SubmitRequest() status = %q, want approved", got.Request.Status)
	}
	if len(requestRepo.decisions) != 1 || requestRepo.decisions[0].Decision != "approved" {
		t.Fatalf("decisions = %+v, want approved decision", requestRepo.decisions)
	}
	if !requestRepo.updates[0].SubmittedAt.Valid || !requestRepo.updates[0].ApprovedAt.Valid {
		t.Fatalf("timestamps = %+v, want submitted and approved", requestRepo.updates[0])
	}
}

func TestSubmitRequestDirectApprovalCreatesSecretViewGrant(t *testing.T) {
	withDeterministicClock(t)
	request := testRequestRow("req-001", "draft", "tl")
	request.Type = "view_secret"
	request.RedactedPayload = []byte(`{"secret":"projects/p/secrets/s"}`)
	requestRepo := &fakeRequestRepository{request: request}
	logic := NewSubmitRequestLogic(context.Background(), testServiceContextWithSecretViews("tl", "active", requestRepo, []db.RoleAssignment{
		scopedRole("tl", "whatsapp_inbox", "mt-dev"),
	}, nil))

	got, err := logic.SubmitRequest(authedRequest(http.MethodPost, "/api/v1/requests/req-001/submit"), &types.RequestPath{RequestId: "req-001"})

	if err != nil {
		t.Fatalf("SubmitRequest() error = %v", err)
	}
	if got.SecretView.Id != "secret_view-fixed" || got.SecretView.Token != "secret-token-fixed" {
		t.Fatalf("secret view grant = %+v, want deterministic grant token", got.SecretView)
	}
	if len(requestRepo.secretViews) != 1 {
		t.Fatalf("created secret views = %d, want 1", len(requestRepo.secretViews))
	}
	arg := requestRepo.secretViews[0]
	if arg.Status != "approved" || arg.ViewerID != "usr-requester" || arg.SingleUseTokenHash != authruntime.HashToken("secret-token-fixed") {
		t.Fatalf("CreateSecretView params = %+v, want approved hashed grant for requester", arg)
	}
	if string(arg.SecretRef) != `{"secret":"projects/p/secrets/s"}` {
		t.Fatalf("secret ref = %s, want redacted payload persisted as ref", arg.SecretRef)
	}
}

func TestSubmitRequestRejectsInvalidTransition(t *testing.T) {
	requestRepo := &fakeRequestRepository{request: testRequestRow("req-001", "approved", "dev")}
	logic := NewSubmitRequestLogic(context.Background(), testServiceContext("dev", "active", requestRepo, []db.RoleAssignment{
		scopedRole("dev", "whatsapp_inbox", "mt-dev"),
	}))

	_, err := logic.SubmitRequest(authedRequest(http.MethodPost, "/api/v1/requests/req-001/submit"), &types.RequestPath{RequestId: "req-001"})

	if !errors.Is(err, ErrInvalidStateTransition) {
		t.Fatalf("SubmitRequest() error = %v, want %v", err, ErrInvalidStateTransition)
	}
}

func TestApproveRequestCreatesDecision(t *testing.T) {
	withDeterministicClock(t)
	requestRepo := &fakeRequestRepository{request: testRequestRow("req-001", "pending_approval", "dev")}
	logic := NewApproveRequestLogic(context.Background(), testServiceContext("tl", "active", requestRepo, []db.RoleAssignment{
		scopedRole("tl", "whatsapp_inbox", "mt-dev"),
	}))

	got, err := logic.ApproveRequest(authedRequest(http.MethodPost, "/api/v1/requests/req-001/approve"), &types.RequestDecisionRequest{RequestId: "req-001", Reason: "looks good"})

	if err != nil {
		t.Fatalf("ApproveRequest() error = %v", err)
	}
	if got.Request.Status != "approved" || len(requestRepo.decisions) != 1 || requestRepo.decisions[0].Decision != "approved" {
		t.Fatalf("ApproveRequest() response=%+v decisions=%+v, want approved", got, requestRepo.decisions)
	}
}

func TestApproveRequestRejectsSelfApproval(t *testing.T) {
	request := testRequestRow("req-001", "pending_approval", "dev")
	request.RequesterID = "usr-actor"
	requestRepo := &fakeRequestRepository{request: request}
	logic := NewApproveRequestLogic(context.Background(), testServiceContext("tl", "active", requestRepo, []db.RoleAssignment{
		scopedRole("tl", "whatsapp_inbox", "mt-dev"),
	}))

	_, err := logic.ApproveRequest(authedRequest(http.MethodPost, "/api/v1/requests/req-001/approve"), &types.RequestDecisionRequest{RequestId: "req-001", Reason: "self"})

	if !errors.Is(err, ErrPermissionDenied) {
		t.Fatalf("ApproveRequest() error = %v, want %v", err, ErrPermissionDenied)
	}
}

func TestRejectCancelAndRetryRequests(t *testing.T) {
	tests := []struct {
		name         string
		start        string
		want         string
		run          func(*fakeRequestRepository, *svc.ServiceContext) (*types.RequestResponse, error)
		wantDecision string
	}{
		{
			name:  "reject pending approval",
			start: "pending_approval",
			want:  "rejected",
			run: func(repo *fakeRequestRepository, svcCtx *svc.ServiceContext) (*types.RequestResponse, error) {
				return NewRejectRequestLogic(context.Background(), svcCtx).RejectRequest(authedRequest(http.MethodPost, "/api/v1/requests/req-001/reject"), &types.RequestDecisionRequest{RequestId: "req-001", Reason: "bad diff"})
			},
			wantDecision: "rejected",
		},
		{
			name:  "cancel draft",
			start: "draft",
			want:  "cancelled",
			run: func(repo *fakeRequestRepository, svcCtx *svc.ServiceContext) (*types.RequestResponse, error) {
				return NewCancelRequestLogic(context.Background(), svcCtx).CancelRequest(authedRequest(http.MethodPost, "/api/v1/requests/req-001/cancel"), &types.RequestDecisionRequest{RequestId: "req-001", Reason: "not needed"})
			},
		},
		{
			name:  "retry failed",
			start: "failed",
			want:  "draft",
			run: func(repo *fakeRequestRepository, svcCtx *svc.ServiceContext) (*types.RequestResponse, error) {
				return NewRetryRequestLogic(context.Background(), svcCtx).RetryRequest(authedRequest(http.MethodPost, "/api/v1/requests/req-001/retry"), &types.RequestDecisionRequest{RequestId: "req-001", Reason: "retry"})
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			withDeterministicClock(t)
			requestRepo := &fakeRequestRepository{request: testRequestRow("req-001", tt.start, "dev")}
			svcCtx := testServiceContext("tl", "active", requestRepo, []db.RoleAssignment{scopedRole("tl", "whatsapp_inbox", "mt-dev")})

			got, err := tt.run(requestRepo, svcCtx)

			if err != nil {
				t.Fatalf("workflow error = %v", err)
			}
			if got.Request.Status != tt.want || requestRepo.updates[0].Status != tt.want {
				t.Fatalf("status response/update = %q/%q, want %q", got.Request.Status, requestRepo.updates[0].Status, tt.want)
			}
			if tt.wantDecision != "" && (len(requestRepo.decisions) != 1 || requestRepo.decisions[0].Decision != tt.wantDecision) {
				t.Fatalf("decisions = %+v, want %s", requestRepo.decisions, tt.wantDecision)
			}
		})
	}
}

func TestExecuteRequestReturnsScopeLockedWhenScopeAlreadyExecuting(t *testing.T) {
	requestRepo := &fakeRequestRepository{request: testRequestRow("req-001", "approved", "sre"), executingCount: 1}
	logic := NewExecuteRequestLogic(context.Background(), testServiceContextWithReaders("sre", "active", requestRepo, []db.RoleAssignment{
		scopedRole("sre", "whatsapp_inbox", "mt-dev"),
	}, successfulReaders()))

	_, err := logic.ExecuteRequest(authedRequest(http.MethodPost, "/api/v1/requests/req-001/execute"), &types.RequestPath{RequestId: "req-001"})

	if !errors.Is(err, ErrScopeLocked) {
		t.Fatalf("ExecuteRequest() error = %v, want %v", err, ErrScopeLocked)
	}
}

func TestExecuteRequestReturnsScopeLockedOnAtomicExecutingConstraint(t *testing.T) {
	requestRepo := &fakeRequestRepository{
		request:  testRequestRow("req-001", "approved", "sre"),
		startErr: &pgconn.PgError{Code: "23505"},
	}
	logic := NewExecuteRequestLogic(context.Background(), testServiceContextWithReaders("sre", "active", requestRepo, []db.RoleAssignment{
		scopedRole("sre", "whatsapp_inbox", "mt-dev"),
	}, successfulReaders()))

	_, err := logic.ExecuteRequest(authedRequest(http.MethodPost, "/api/v1/requests/req-001/execute"), &types.RequestPath{RequestId: "req-001"})

	if !errors.Is(err, ErrScopeLocked) {
		t.Fatalf("ExecuteRequest() error = %v, want %v", err, ErrScopeLocked)
	}
}

func TestExecuteRequestReturnsScopeLockedWhenAlreadyStarted(t *testing.T) {
	requestRepo := &fakeRequestRepository{
		request:  testRequestRow("req-001", "approved", "sre"),
		startErr: pgx.ErrNoRows,
	}
	logic := NewExecuteRequestLogic(context.Background(), testServiceContextWithReaders("sre", "active", requestRepo, []db.RoleAssignment{
		scopedRole("sre", "whatsapp_inbox", "mt-dev"),
	}, successfulReaders()))

	_, err := logic.ExecuteRequest(authedRequest(http.MethodPost, "/api/v1/requests/req-001/execute"), &types.RequestPath{RequestId: "req-001"})

	if !errors.Is(err, ErrScopeLocked) {
		t.Fatalf("ExecuteRequest() error = %v, want %v", err, ErrScopeLocked)
	}
}

func TestExecuteRequestMovesRevisionMismatchToConflicted(t *testing.T) {
	request := testRequestRow("req-001", "approved", "sre")
	request.ExpectedNativeRevision = pgtype.Text{String: "rv-old", Valid: true}
	requestRepo := &fakeRequestRepository{request: request}
	logic := NewExecuteRequestLogic(context.Background(), testServiceContextWithReaders("sre", "active", requestRepo, []db.RoleAssignment{
		scopedRole("sre", "whatsapp_inbox", "mt-dev"),
	}, successfulReaders()))

	got, err := logic.ExecuteRequest(authedRequest(http.MethodPost, "/api/v1/requests/req-001/execute"), &types.RequestPath{RequestId: "req-001"})

	if err != nil {
		t.Fatalf("ExecuteRequest() error = %v", err)
	}
	if got.Request.Status != "conflicted" {
		t.Fatalf("ExecuteRequest() status = %q, want conflicted", got.Request.Status)
	}
	if len(requestRepo.updates) < 2 || requestRepo.updates[0].Status != "executing" || requestRepo.updates[1].Status != "conflicted" {
		t.Fatalf("updates = %+v, want executing then conflicted", requestRepo.updates)
	}
}

func TestExecuteRequestCompletesWithFakeAdapter(t *testing.T) {
	request := testRequestRow("req-001", "approved", "sre")
	request.ExpectedNativeRevision = pgtype.Text{String: "rv-001", Valid: true}
	requestRepo := &fakeRequestRepository{request: request}
	logic := NewExecuteRequestLogic(context.Background(), testServiceContextWithReaders("sre", "active", requestRepo, []db.RoleAssignment{
		scopedRole("sre", "whatsapp_inbox", "mt-dev"),
	}, successfulReaders()))

	got, err := logic.ExecuteRequest(authedRequest(http.MethodPost, "/api/v1/requests/req-001/execute"), &types.RequestPath{RequestId: "req-001"})

	if err != nil {
		t.Fatalf("ExecuteRequest() error = %v", err)
	}
	if got.Request.Status != "completed" {
		t.Fatalf("ExecuteRequest() status = %q, want completed", got.Request.Status)
	}
	if len(requestRepo.updates) < 2 || requestRepo.updates[0].Status != "executing" || requestRepo.updates[len(requestRepo.updates)-1].Status != "completed" {
		t.Fatalf("updates = %+v, want executing then completed", requestRepo.updates)
	}
}

func TestFinalizeSourceVersionCreatesNextVersionAndUpdatesCurrent(t *testing.T) {
	withDeterministicClock(t)
	repo := &fakeVersionRepository{
		latest: db.SourceVersion{ID: "sv-old", SourceID: "src-env", VersionNo: 7},
	}
	request := testRequestRow("req-001", "executing", "sre")
	request.RedactedPayload = []byte(`{"LOG_LEVEL":"debug"}`)
	request.RedactedDiff = []byte(`{"LOG_LEVEL":["info","debug"]}`)

	err := finalizeSourceVersion(context.Background(), repo, request, testRegistryRepository().source, "snapshot-uri", "rv-002")

	if err != nil {
		t.Fatalf("finalizeSourceVersion() error = %v", err)
	}
	if len(repo.snapshots) != 1 || repo.snapshots[0].StorageUri != "snapshot-uri" || repo.snapshots[0].EncryptionKeyRef != module10FakeEncryptionKeyRef {
		t.Fatalf("snapshots = %+v, want fake snapshot metadata", repo.snapshots)
	}
	if len(repo.versions) != 1 || repo.versions[0].VersionNo != 8 || repo.versions[0].ParentVersionID.String != "sv-old" || repo.versions[0].NativeRevision != "rv-002" {
		t.Fatalf("versions = %+v, want next version", repo.versions)
	}
	if len(repo.currentCalls) != 1 || repo.currentCalls[0].CurrentVersionID.String != "source_version-fixed" {
		t.Fatalf("current version calls = %+v, want current source_version-fixed", repo.currentCalls)
	}
}

func TestExecuteRequestMovesFinalizeStepFailureToFinalizeFailed(t *testing.T) {
	request := testRequestRow("req-001", "approved", "sre")
	request.ExpectedNativeRevision = pgtype.Text{String: "rv-001", Valid: true}
	requestRepo := &fakeRequestRepository{request: request, stepErr: errors.New("step insert failed")}
	logic := NewExecuteRequestLogic(context.Background(), testServiceContextWithReaders("sre", "active", requestRepo, []db.RoleAssignment{
		scopedRole("sre", "whatsapp_inbox", "mt-dev"),
	}, successfulReaders()))

	got, err := logic.ExecuteRequest(authedRequest(http.MethodPost, "/api/v1/requests/req-001/execute"), &types.RequestPath{RequestId: "req-001"})

	if err != nil {
		t.Fatalf("ExecuteRequest() error = %v", err)
	}
	if got.Request.Status != "finalize_failed" {
		t.Fatalf("ExecuteRequest() status = %q, want finalize_failed", got.Request.Status)
	}
}

type fakeRepositories struct {
	auth     repository.AuthSessionRepository
	registry repository.RegistryRepository
	requests repository.RequestRepository
	secrets  repository.SecretViewRepository
	audit    repository.AuditRepository
	versions repository.VersionRepository
	users    repository.UserRepository
}

func (f fakeRepositories) AuthSessions() repository.AuthSessionRepository { return f.auth }
func (f fakeRepositories) Registry() repository.RegistryRepository        { return f.registry }
func (f fakeRepositories) Requests() repository.RequestRepository         { return f.requests }
func (f fakeRepositories) SecretViews() repository.SecretViewRepository   { return f.secrets }
func (f fakeRepositories) Audit() repository.AuditRepository              { return f.audit }
func (f fakeRepositories) Versions() repository.VersionRepository         { return f.versions }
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
	service     db.Service
	environment db.Environment
	source      db.Source
	fragment    db.Fragment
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
func (f *fakeRegistryRepository) GetFragmentByID(ctx context.Context, id string) (db.Fragment, error) {
	if f.fragment.ID == id {
		return f.fragment, nil
	}
	return db.Fragment{}, pgx.ErrNoRows
}

type fakeRequestRepository struct {
	request           db.Request
	idempotentRequest db.Request
	executingCount    int64
	stepErr           error
	updateErr         error
	startErr          error
	created           []db.CreateRequestParams
	updates           []db.UpdateRequestStatusParams
	decisions         []db.CreateRequestDecisionParams
	steps             []db.CreateRequestStepParams
	secretViews       []db.CreateSecretViewParams
}

var _ repository.RequestRepository = (*fakeRequestRepository)(nil)

func (f *fakeRequestRepository) CountExecutingRequestsByScope(context.Context, db.CountExecutingRequestsByScopeParams) (int64, error) {
	return f.executingCount, nil
}

func (f *fakeRequestRepository) CreateRequest(ctx context.Context, arg db.CreateRequestParams) (db.Request, error) {
	f.created = append(f.created, arg)
	created := testRequestRow(arg.ID, arg.Status, arg.RequesterRole)
	created.RequestNo = arg.RequestNo
	created.Type = arg.Type
	created.ServiceID = arg.ServiceID
	created.EnvironmentID = arg.EnvironmentID
	created.SourceID = arg.SourceID
	created.FragmentID = arg.FragmentID
	created.RequesterID = arg.RequesterID
	created.RequiredApproverRole = arg.RequiredApproverRole
	created.ApprovalRule = arg.ApprovalRule
	f.request = created
	return created, nil
}
func (f *fakeRequestRepository) GetRequestByID(ctx context.Context, id string) (db.Request, error) {
	if f.request.ID == id {
		return f.request, nil
	}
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
func (f *fakeRequestRepository) UpdateRequestStatus(ctx context.Context, arg db.UpdateRequestStatusParams) (db.Request, error) {
	if f.updateErr != nil {
		return db.Request{}, f.updateErr
	}
	f.updates = append(f.updates, arg)
	f.request.Status = arg.Status
	f.request.SubmittedAt = arg.SubmittedAt
	f.request.ApprovedAt = arg.ApprovedAt
	f.request.ExecutedAt = arg.ExecutedAt
	f.request.CompletedAt = arg.CompletedAt
	return f.request, nil
}
func (f *fakeRequestRepository) StartRequestExecution(ctx context.Context, arg db.StartRequestExecutionParams) (db.Request, error) {
	if f.startErr != nil {
		return db.Request{}, f.startErr
	}
	f.updates = append(f.updates, db.UpdateRequestStatusParams{
		ID:         arg.ID,
		Status:     "executing",
		ExecutedAt: arg.ExecutedAt,
	})
	f.request.Status = "executing"
	f.request.ExecutedAt = arg.ExecutedAt
	return f.request, nil
}
func (f *fakeRequestRepository) CreateRequestDecision(ctx context.Context, arg db.CreateRequestDecisionParams) (db.RequestDecision, error) {
	f.decisions = append(f.decisions, arg)
	return db.RequestDecision{ID: arg.ID, RequestID: arg.RequestID, Decision: arg.Decision, ActorID: arg.ActorID, ActorRole: arg.ActorRole, Reason: arg.Reason, CreatedAt: arg.CreatedAt}, nil
}
func (f *fakeRequestRepository) CreateRequestStep(ctx context.Context, arg db.CreateRequestStepParams) (db.RequestStep, error) {
	if f.stepErr != nil {
		return db.RequestStep{}, f.stepErr
	}
	f.steps = append(f.steps, arg)
	return db.RequestStep{ID: arg.ID, RequestID: arg.RequestID, StepName: arg.StepName, Status: arg.Status, Metadata: arg.Metadata}, nil
}
func (f *fakeRequestRepository) TransitionWithSecretViewGrant(ctx context.Context, arg repository.TransitionWithSecretViewGrantParams) (db.Request, db.SecretView, error) {
	updated, err := f.UpdateRequestStatus(ctx, arg.Update)
	if err != nil {
		return db.Request{}, db.SecretView{}, err
	}
	if arg.Decision != nil {
		if _, err := f.CreateRequestDecision(ctx, *arg.Decision); err != nil {
			return db.Request{}, db.SecretView{}, err
		}
	}
	for _, step := range arg.Steps {
		if _, err := f.CreateRequestStep(ctx, step); err != nil {
			return db.Request{}, db.SecretView{}, err
		}
	}
	f.secretViews = append(f.secretViews, arg.SecretView)
	return updated, db.SecretView{
		ID:                 arg.SecretView.ID,
		RequestID:          arg.SecretView.RequestID,
		SourceID:           arg.SecretView.SourceID,
		FragmentID:         arg.SecretView.FragmentID,
		SecretRef:          arg.SecretView.SecretRef,
		ViewerID:           arg.SecretView.ViewerID,
		Status:             arg.SecretView.Status,
		SingleUseTokenHash: arg.SecretView.SingleUseTokenHash,
		ExpiresAt:          arg.SecretView.ExpiresAt,
		CreatedAt:          arg.SecretView.CreatedAt,
	}, nil
}

type fakeSecretViewRepository struct {
	created []db.CreateSecretViewParams
}

var _ repository.SecretViewRepository = (*fakeSecretViewRepository)(nil)

func (f *fakeSecretViewRepository) CreateSecretView(ctx context.Context, arg db.CreateSecretViewParams) (db.SecretView, error) {
	f.created = append(f.created, arg)
	return db.SecretView{
		ID:                 arg.ID,
		RequestID:          arg.RequestID,
		SourceID:           arg.SourceID,
		FragmentID:         arg.FragmentID,
		SecretRef:          arg.SecretRef,
		ViewerID:           arg.ViewerID,
		Status:             arg.Status,
		SingleUseTokenHash: arg.SingleUseTokenHash,
		ExpiresAt:          arg.ExpiresAt,
		CreatedAt:          arg.CreatedAt,
	}, nil
}
func (f *fakeSecretViewRepository) GetSecretViewByID(context.Context, string) (db.SecretView, error) {
	return db.SecretView{}, pgx.ErrNoRows
}
func (f *fakeSecretViewRepository) GetApprovedSecretViewForConsume(context.Context, db.GetApprovedSecretViewForConsumeParams) (db.SecretView, error) {
	return db.SecretView{}, pgx.ErrNoRows
}
func (f *fakeSecretViewRepository) MarkSecretViewConsumed(context.Context, db.MarkSecretViewConsumedParams) (db.SecretView, error) {
	return db.SecretView{}, pgx.ErrNoRows
}
func (f *fakeSecretViewRepository) UpdateSecretViewStatus(context.Context, db.UpdateSecretViewStatusParams) (db.SecretView, error) {
	return db.SecretView{}, nil
}

type fakeVersionRepository struct {
	latest       db.SourceVersion
	latestErr    error
	snapshots    []db.CreateSnapshotParams
	versions     []db.CreateSourceVersionParams
	currentCalls []db.SetSourceCurrentVersionParams
	createErr    error
}

var _ repository.VersionRepository = (*fakeVersionRepository)(nil)

func (f *fakeVersionRepository) CreateSnapshot(ctx context.Context, arg db.CreateSnapshotParams) (db.Snapshot, error) {
	if f.createErr != nil {
		return db.Snapshot{}, f.createErr
	}
	f.snapshots = append(f.snapshots, arg)
	return db.Snapshot{ID: arg.ID, SourceID: arg.SourceID, StorageUri: arg.StorageUri, ContentHash: arg.ContentHash, EncryptionKeyRef: arg.EncryptionKeyRef, ContainsSensitiveMaterial: arg.ContainsSensitiveMaterial, CreatedByRequestID: arg.CreatedByRequestID, CreatedAt: arg.CreatedAt}, nil
}
func (f *fakeVersionRepository) CreateSourceVersion(ctx context.Context, arg db.CreateSourceVersionParams) (db.SourceVersion, error) {
	if f.createErr != nil {
		return db.SourceVersion{}, f.createErr
	}
	f.versions = append(f.versions, arg)
	return db.SourceVersion{ID: arg.ID, SourceID: arg.SourceID, VersionNo: arg.VersionNo, ParentVersionID: arg.ParentVersionID, OriginRequestID: arg.OriginRequestID, NativeRevision: arg.NativeRevision, SnapshotID: arg.SnapshotID, RedactedSummary: arg.RedactedSummary, CreatedAt: arg.CreatedAt}, nil
}
func (f *fakeVersionRepository) GetSourceVersionByID(context.Context, string) (db.SourceVersion, error) {
	return db.SourceVersion{}, pgx.ErrNoRows
}
func (f *fakeVersionRepository) GetLatestSourceVersionForSource(context.Context, string) (db.SourceVersion, error) {
	if f.latestErr != nil {
		return db.SourceVersion{}, f.latestErr
	}
	if f.latest.ID == "" {
		return db.SourceVersion{}, pgx.ErrNoRows
	}
	return f.latest, nil
}
func (f *fakeVersionRepository) ListSourceVersions(context.Context, string) ([]db.SourceVersion, error) {
	return nil, nil
}
func (f *fakeVersionRepository) SetSourceCurrentVersion(ctx context.Context, arg db.SetSourceCurrentVersionParams) error {
	if f.createErr != nil {
		return f.createErr
	}
	f.currentCalls = append(f.currentCalls, arg)
	return nil
}

type fakeAuditRepository struct {
	events []db.CreateAuditEventParams
}

var _ repository.AuditRepository = (*fakeAuditRepository)(nil)

func (f *fakeAuditRepository) CreateAuditEvent(ctx context.Context, arg db.CreateAuditEventParams) (db.AuditEvent, error) {
	f.events = append(f.events, arg)
	return db.AuditEvent{ID: arg.ID}, nil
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

func testServiceContext(role string, status string, requestRepo repository.RequestRepository, assignments []db.RoleAssignment) *svc.ServiceContext {
	return testServiceContextWithReaders(role, status, requestRepo, assignments, nil)
}

func testServiceContextWithReaders(role string, status string, requestRepo repository.RequestRepository, assignments []db.RoleAssignment, readers *adapter.Registry) *svc.ServiceContext {
	return testServiceContextFull(role, status, requestRepo, assignments, nil, readers)
}

func testServiceContextWithSecretViews(role string, status string, requestRepo repository.RequestRepository, assignments []db.RoleAssignment, secretViews repository.SecretViewRepository) *svc.ServiceContext {
	return testServiceContextFull(role, status, requestRepo, assignments, secretViews, nil)
}

func testServiceContextFull(role string, status string, requestRepo repository.RequestRepository, assignments []db.RoleAssignment, secretViews repository.SecretViewRepository, readers *adapter.Registry) *svc.ServiceContext {
	authRepo := &fakeAuthSessionRepository{activeSession: activeSessionRow(role, status)}
	return &svc.ServiceContext{
		Repositories: fakeRepositories{
			auth:     authRepo,
			registry: testRegistryRepository(),
			requests: requestRepo,
			secrets:  secretViews,
			audit:    &fakeAuditRepository{},
			versions: &fakeVersionRepository{},
			users:    &fakeUserRepository{assignments: assignments},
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

func successfulReaders() *adapter.Registry {
	return adapter.NewRegistry(map[string]adapter.Connector{
		"cloud_run_envs": &adapter.MemoryConnector{
			Results: map[string]adapter.ReadResult{
				"src-env/frag-envs": {NativeRevision: "rv-001", Format: "env_table", Rendered: "LOG_LEVEL=info"},
			},
			BackupSnapshotID:    "snapshot-001",
			ApplyNativeRevision: "rv-002",
		},
	})
}

func testRegistryRepository() *fakeRegistryRepository {
	return &fakeRegistryRepository{
		service:     db.Service{ID: "svc-001", Name: "whatsapp_inbox", OwnerTeam: "sre", DeploymentType: "cloud_run", Status: "active"},
		environment: db.Environment{ID: "env-001", ServiceID: "svc-001", Name: "mt-dev", Stage: "dev", Status: "active"},
		source:      db.Source{ID: "src-env", ServiceID: "svc-001", EnvironmentID: "env-001", SourceType: "cloud_run_envs", Status: "active"},
		fragment:    db.Fragment{ID: "frag-envs", SourceID: "src-env", FragmentKey: "envs", FragmentType: "env_table", Selector: []byte(`{"path":"envs"}`), Editable: true},
	}
}

func scopedRole(role string, service string, environment string) db.RoleAssignment {
	return db.RoleAssignment{
		ID:              "ra-001",
		UserID:          "usr-actor",
		Role:            role,
		ScopeType:       "service_environment",
		ServiceName:     pgtype.Text{String: service, Valid: true},
		EnvironmentName: pgtype.Text{String: environment, Valid: true},
	}
}

func testRequestRow(id string, status string, role string) db.Request {
	return db.Request{
		ID:            id,
		RequestNo:     "REQ-001",
		Type:          "change_config",
		Status:        status,
		ServiceID:     "svc-001",
		EnvironmentID: "env-001",
		SourceID:      "src-env",
		FragmentID:    pgtype.Text{String: "frag-envs", Valid: true},
		RequesterID:   "usr-requester",
		RequesterRole: role,
	}
}

func activeSessionRow(role string, status string) db.GetActiveSessionByHashRow {
	return db.GetActiveSessionByHashRow{
		ID:             "ses-001",
		UserID:         "usr-actor",
		Email:          "actor@example.test",
		DisplayName:    "Actor",
		Role:           role,
		Status:         status,
		SessionHash:    authruntime.HashToken("test-token"),
		CsrfSecretHash: authruntime.HashToken("csrf-secret"),
		ExpiresAt:      pgtype.Timestamptz{Time: time.Now().Add(time.Hour), Valid: true},
	}
}

func authedRequest(method string, target string) *http.Request {
	req := httptest.NewRequest(method, target, nil)
	req.AddCookie(&http.Cookie{Name: "cc_session", Value: "test-token"})
	return req
}

func withDeterministicClock(t *testing.T) {
	t.Helper()
	fixedNow := time.Date(2024, 1, 1, 10, 0, 0, 0, time.UTC)
	oldNow := now
	oldNewID := newID
	oldNewSecretViewToken := newSecretViewToken
	now = func() time.Time { return fixedNow }
	newID = func(prefix string) string { return prefix + "-fixed" }
	newSecretViewToken = func() (string, error) { return "secret-token-fixed", nil }
	t.Cleanup(func() {
		now = oldNow
		newID = oldNewID
		newSecretViewToken = oldNewSecretViewToken
	})
}
