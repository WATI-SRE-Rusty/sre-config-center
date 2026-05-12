package users

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/wati/config-center/apps/api/internal/authruntime"
	"github.com/wati/config-center/apps/api/internal/repository"
	"github.com/wati/config-center/apps/api/internal/repository/db"
	"github.com/wati/config-center/apps/api/internal/svc"
	"github.com/wati/config-center/apps/api/internal/types"
)

func TestListUsersRequiresManageUsers(t *testing.T) {
	svcCtx := testServiceContext("dev", &fakeUserRepository{}, &fakeAuditRepository{})
	logic := NewListUsersLogic(context.Background(), svcCtx)

	_, err := logic.ListUsers(testRequest())

	if !errors.Is(err, ErrPermissionDenied) {
		t.Fatalf("ListUsers() error = %v, want %v", err, ErrPermissionDenied)
	}
}

func TestListUsersReturnsPermissionSummary(t *testing.T) {
	usersRepo := &fakeUserRepository{users: []db.User{
		testUser("usr-dev", "dev@example.test", "dev"),
		testUser("usr-admin", "admin@example.test", "admin"),
	}}
	svcCtx := testServiceContext("sre", usersRepo, &fakeAuditRepository{})
	logic := NewListUsersLogic(context.Background(), svcCtx)

	got, err := logic.ListUsers(testRequest())

	if err != nil {
		t.Fatalf("ListUsers() error = %v", err)
	}
	if len(got.Users) != 2 {
		t.Fatalf("ListUsers() users = %d, want 2", len(got.Users))
	}
	if got.Users[0].Id != "usr-dev" || got.Users[0].PermissionsSummary.CanManageUsers {
		t.Fatalf("dev user summary = %+v, want no manage users permission", got.Users[0])
	}
	if got.Users[1].Id != "usr-admin" || !got.Users[1].PermissionsSummary.CanManageUsers {
		t.Fatalf("admin user summary = %+v, want manage users permission", got.Users[1])
	}
}

func TestUpdateUserUsesPathUserIDAndDoesNotMutateEmail(t *testing.T) {
	usersRepo := &fakeUserRepository{
		updateUserResult: testUser("usr-target", "existing@example.test", "dev"),
	}
	svcCtx := testServiceContext("admin", usersRepo, &fakeAuditRepository{})
	logic := NewUpdateUserLogic(context.Background(), svcCtx)

	got, err := logic.UpdateUser(testRequest(), &types.UpdateUserRequest{
		UserId:      "usr-target",
		DisplayName: "Renamed User",
		Status:      "active",
	})

	if err != nil {
		t.Fatalf("UpdateUser() error = %v", err)
	}
	if len(usersRepo.updateUserParams) != 1 {
		t.Fatalf("UpdateUserProfileAndStatus calls = %d, want 1", len(usersRepo.updateUserParams))
	}
	arg := usersRepo.updateUserParams[0]
	if arg.ID != "usr-target" {
		t.Fatalf("UpdateUserProfileAndStatus ID = %q, want req.UserId", arg.ID)
	}
	if !arg.DisplayName.Valid || arg.DisplayName.String != "Renamed User" {
		t.Fatalf("DisplayName param = %+v, want Renamed User", arg.DisplayName)
	}
	if !arg.Status.Valid || arg.Status.String != "active" {
		t.Fatalf("Status param = %+v, want active", arg.Status)
	}
	if got.User.Email != "existing@example.test" {
		t.Fatalf("UpdateUser() Email = %q, want repository email unchanged", got.User.Email)
	}
	if len(usersRepo.updateAuditEvents) != 1 || usersRepo.updateAuditEvents[0].Action != "user.updated" {
		t.Fatalf("audit events = %+v, want user.updated", usersRepo.updateAuditEvents)
	}
}

func TestUpdateUserSuspendsUser(t *testing.T) {
	usersRepo := &fakeUserRepository{
		updateUserResult: testUser("usr-target", "target@example.test", "dev"),
	}
	usersRepo.updateUserResult.Status = "suspended"
	svcCtx := testServiceContext("sre", usersRepo, &fakeAuditRepository{})
	logic := NewUpdateUserLogic(context.Background(), svcCtx)

	got, err := logic.UpdateUser(testRequest(), &types.UpdateUserRequest{
		UserId: "usr-target",
		Status: "suspended",
	})

	if err != nil {
		t.Fatalf("UpdateUser() error = %v", err)
	}
	if got.User.Status != "suspended" {
		t.Fatalf("UpdateUser() Status = %q, want suspended", got.User.Status)
	}
	if usersRepo.updateUserParams[0].DisplayName.Valid {
		t.Fatalf("DisplayName param = %+v, want null when omitted", usersRepo.updateUserParams[0].DisplayName)
	}
}

func TestUpdateUserAuditFailureDoesNotRecordMutation(t *testing.T) {
	auditErr := errors.New("audit unavailable")
	usersRepo := &fakeUserRepository{updateAuditErr: auditErr}
	svcCtx := testServiceContext("admin", usersRepo, &fakeAuditRepository{})
	logic := NewUpdateUserLogic(context.Background(), svcCtx)

	_, err := logic.UpdateUser(testRequest(), &types.UpdateUserRequest{
		UserId: "usr-target",
		Status: "suspended",
	})

	if !errors.Is(err, auditErr) {
		t.Fatalf("UpdateUser() error = %v, want audit error", err)
	}
	if len(usersRepo.updateUserParams) != 0 || len(usersRepo.updateAuditEvents) != 0 {
		t.Fatalf("update state after audit failure = params:%d audits:%d, want no recorded mutation", len(usersRepo.updateUserParams), len(usersRepo.updateAuditEvents))
	}
}

func TestUpdateUserRolesRevokesAndCreatesAssignmentsAndAudits(t *testing.T) {
	fixedNow := time.Date(2026, 5, 11, 10, 0, 0, 0, time.UTC)
	oldNow := now
	oldNewID := newID
	now = func() time.Time { return fixedNow }
	newID = func(prefix string) string { return prefix + "-fixed" }
	t.Cleanup(func() {
		now = oldNow
		newID = oldNewID
	})

	usersRepo := &fakeUserRepository{}
	svcCtx := testServiceContext("admin", usersRepo, &fakeAuditRepository{})
	logic := NewUpdateUserRolesLogic(context.Background(), svcCtx)

	got, err := logic.UpdateUserRoles(testRequest(), &types.UpdateUserRolesRequest{
		UserId: "usr-target",
		Roles: []types.RoleAssignmentInput{{
			Role:      "sre",
			ScopeType: "global",
		}},
		Reason: "on-call rotation",
	})

	if err != nil {
		t.Fatalf("UpdateUserRoles() error = %v", err)
	}
	if len(usersRepo.revokeRoleParams) != 1 {
		t.Fatalf("replace role calls = %d, want 1", len(usersRepo.revokeRoleParams))
	}
	if usersRepo.revokeRoleParams[0].UserID != "usr-target" || usersRepo.revokeRoleParams[0].RevokedAt.Time != fixedNow {
		t.Fatalf("revoke params = %+v, want target user and fixed time", usersRepo.revokeRoleParams[0])
	}
	if len(usersRepo.createRoleParams) != 1 {
		t.Fatalf("CreateRoleAssignment calls = %d, want 1", len(usersRepo.createRoleParams))
	}
	create := usersRepo.createRoleParams[0]
	if create.UserID != "usr-target" || create.Role != "sre" || create.ScopeType != "global" {
		t.Fatalf("CreateRoleAssignment params = %+v, want global sre for target user", create)
	}
	if !create.GrantedBy.Valid || create.GrantedBy.String != "usr-actor" {
		t.Fatalf("GrantedBy = %+v, want actor user ID", create.GrantedBy)
	}
	if create.ServiceName.Valid || create.EnvironmentName.Valid {
		t.Fatalf("global scope names = service:%+v env:%+v, want null", create.ServiceName, create.EnvironmentName)
	}
	if got.UserId != "usr-target" || len(got.Roles) != 1 || got.Roles[0].GrantedBy != "usr-actor" {
		t.Fatalf("UpdateUserRoles() response = %+v, want created role assignment", got)
	}
	if len(usersRepo.replaceAuditEvents) != 1 {
		t.Fatalf("audit events = %d, want 1", len(usersRepo.replaceAuditEvents))
	}
	audit := usersRepo.replaceAuditEvents[0]
	if audit.Action != "user.roles_updated" || audit.Result != "succeeded" {
		t.Fatalf("audit action/result = %q/%q, want user.roles_updated/succeeded", audit.Action, audit.Result)
	}
	if audit.ActorUserID.String != "usr-actor" || audit.ActorEmail != "actor@example.test" || audit.ActorRole.String != "admin" {
		t.Fatalf("audit actor fields = %+v, want actor identity", audit)
	}
	var metadata map[string]any
	if err := json.Unmarshal(audit.RedactedMetadata, &metadata); err != nil {
		t.Fatalf("audit metadata is not JSON: %v", err)
	}
	if metadata["target_user_id"] != "usr-target" || metadata["reason"] != "on-call rotation" || metadata["role_count"].(float64) != 1 {
		t.Fatalf("audit metadata = %+v, want target_user_id, role_count, reason", metadata)
	}
}

func TestUpdateUserRolesValidatesRoleInputs(t *testing.T) {
	tests := []struct {
		name string
		role types.RoleAssignmentInput
	}{
		{name: "bad role", role: types.RoleAssignmentInput{Role: "owner", ScopeType: "global"}},
		{name: "bad scope", role: types.RoleAssignmentInput{Role: "dev", ScopeType: "team"}},
		{name: "global rejects service name", role: types.RoleAssignmentInput{Role: "dev", ScopeType: "global", ServiceName: "api"}},
		{name: "global rejects environment name", role: types.RoleAssignmentInput{Role: "dev", ScopeType: "global", EnvironmentName: "prod"}},
		{name: "service missing service name", role: types.RoleAssignmentInput{Role: "dev", ScopeType: "service"}},
		{name: "service rejects environment name", role: types.RoleAssignmentInput{Role: "dev", ScopeType: "service", ServiceName: "api", EnvironmentName: "prod"}},
		{name: "service environment missing environment", role: types.RoleAssignmentInput{Role: "dev", ScopeType: "service_environment", ServiceName: "api"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			usersRepo := &fakeUserRepository{}
			svcCtx := testServiceContext("admin", usersRepo, &fakeAuditRepository{})
			logic := NewUpdateUserRolesLogic(context.Background(), svcCtx)

			_, err := logic.UpdateUserRoles(testRequest(), &types.UpdateUserRolesRequest{
				UserId: "usr-target",
				Roles:  []types.RoleAssignmentInput{tt.role},
			})

			if !errors.Is(err, ErrInvalidRequest) {
				t.Fatalf("UpdateUserRoles() error = %v, want %v", err, ErrInvalidRequest)
			}
			if len(usersRepo.revokeRoleParams) != 0 || len(usersRepo.createRoleParams) != 0 {
				t.Fatalf("role mutation calls = revoke:%d create:%d, want none before validation error", len(usersRepo.revokeRoleParams), len(usersRepo.createRoleParams))
			}
		})
	}
}

func TestUpdateUserRolesTrimsWhitespaceScopeNamesBeforePersistence(t *testing.T) {
	tests := []struct {
		name        string
		role        types.RoleAssignmentInput
		wantService pgtype.Text
		wantEnv     pgtype.Text
	}{
		{
			name: "global whitespace names become null",
			role: types.RoleAssignmentInput{
				Role:            "sre",
				ScopeType:       "global",
				ServiceName:     "   ",
				EnvironmentName: "\t",
			},
		},
		{
			name: "service trims service name and whitespace env becomes null",
			role: types.RoleAssignmentInput{
				Role:            "qa",
				ScopeType:       "service",
				ServiceName:     "  whatsapp_inbox  ",
				EnvironmentName: "  ",
			},
			wantService: text("whatsapp_inbox"),
		},
		{
			name: "service environment trims both names",
			role: types.RoleAssignmentInput{
				Role:            "dev",
				ScopeType:       "service_environment",
				ServiceName:     " whatsapp_inbox ",
				EnvironmentName: " mt-dev-analytics ",
			},
			wantService: text("whatsapp_inbox"),
			wantEnv:     text("mt-dev-analytics"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			usersRepo := &fakeUserRepository{}
			svcCtx := testServiceContext("admin", usersRepo, &fakeAuditRepository{})
			logic := NewUpdateUserRolesLogic(context.Background(), svcCtx)

			_, err := logic.UpdateUserRoles(testRequest(), &types.UpdateUserRolesRequest{
				UserId: "usr-target",
				Roles:  []types.RoleAssignmentInput{tt.role},
				Reason: "normalize whitespace",
			})

			if err != nil {
				t.Fatalf("UpdateUserRoles() error = %v", err)
			}
			if len(usersRepo.createRoleParams) != 1 {
				t.Fatalf("CreateRoleAssignment calls = %d, want 1", len(usersRepo.createRoleParams))
			}
			got := usersRepo.createRoleParams[0]
			if got.ServiceName != tt.wantService || got.EnvironmentName != tt.wantEnv {
				t.Fatalf("persisted scope names = service:%+v env:%+v, want service:%+v env:%+v", got.ServiceName, got.EnvironmentName, tt.wantService, tt.wantEnv)
			}
		})
	}
}

func TestUpdateUserRolesCreateFailureDoesNotPartiallyReplaceRoles(t *testing.T) {
	createErr := errors.New("create role failed")
	usersRepo := &fakeUserRepository{
		roles: []db.RoleAssignment{{
			ID:        "ra-existing",
			UserID:    "usr-target",
			Role:      "dev",
			ScopeType: "global",
		}},
		replaceCreateErrAt: 1,
		replaceCreateErr:   createErr,
	}
	auditRepo := &fakeAuditRepository{}
	svcCtx := testServiceContext("admin", usersRepo, auditRepo)
	logic := NewUpdateUserRolesLogic(context.Background(), svcCtx)

	_, err := logic.UpdateUserRoles(testRequest(), &types.UpdateUserRolesRequest{
		UserId: "usr-target",
		Roles: []types.RoleAssignmentInput{
			{Role: "sre", ScopeType: "global"},
			{Role: "qa", ScopeType: "service", ServiceName: "api"},
		},
		Reason: "bulk replace",
	})

	if !errors.Is(err, createErr) {
		t.Fatalf("UpdateUserRoles() error = %v, want create error", err)
	}
	if len(usersRepo.roles) != 1 || usersRepo.roles[0].ID != "ra-existing" {
		t.Fatalf("roles after failed replace = %+v, want original roles unchanged", usersRepo.roles)
	}
	if len(auditRepo.createAuditEventParams) != 0 {
		t.Fatalf("audit events = %d, want none after failed atomic replace", len(auditRepo.createAuditEventParams))
	}
}

func TestUpdateUserRolesAuditFailureDoesNotMutateRoles(t *testing.T) {
	auditErr := errors.New("audit insert failed")
	usersRepo := &fakeUserRepository{
		roles: []db.RoleAssignment{{
			ID:        "ra-existing",
			UserID:    "usr-target",
			Role:      "dev",
			ScopeType: "global",
		}},
		replaceAuditErr: auditErr,
	}
	svcCtx := testServiceContext("admin", usersRepo, &fakeAuditRepository{})
	logic := NewUpdateUserRolesLogic(context.Background(), svcCtx)

	_, err := logic.UpdateUserRoles(testRequest(), &types.UpdateUserRolesRequest{
		UserId: "usr-target",
		Roles:  []types.RoleAssignmentInput{{Role: "sre", ScopeType: "global"}},
		Reason: "audit failure",
	})

	if !errors.Is(err, auditErr) {
		t.Fatalf("UpdateUserRoles() error = %v, want audit error", err)
	}
	if len(usersRepo.roles) != 1 || usersRepo.roles[0].ID != "ra-existing" {
		t.Fatalf("roles after failed audit = %+v, want original roles unchanged", usersRepo.roles)
	}
}

func TestGetUserAndGetUserRolesReturnMappedResponses(t *testing.T) {
	usersRepo := &fakeUserRepository{
		userByID: testUser("usr-target", "target@example.test", "admin"),
		roles: []db.RoleAssignment{{
			ID:              "ra-service-env",
			UserID:          "usr-target",
			Role:            "qa",
			ScopeType:       "service_environment",
			ServiceName:     text("whatsapp_inbox"),
			EnvironmentName: text("mt-dev-analytics"),
			GrantedBy:       text("usr-actor"),
			GrantedAt:       timestamptz(time.Date(2026, 5, 11, 10, 30, 0, 0, time.UTC)),
		}},
	}
	svcCtx := testServiceContext("sre", usersRepo, &fakeAuditRepository{})

	userResp, err := NewGetUserLogic(context.Background(), svcCtx).GetUser(testRequest(), &types.UserPath{UserId: "usr-target"})
	if err != nil {
		t.Fatalf("GetUser() error = %v", err)
	}
	if userResp.User.Id != "usr-target" || !userResp.User.PermissionsSummary.CanManageUsers {
		t.Fatalf("GetUser() response = %+v, want mapped admin user", userResp)
	}

	rolesResp, err := NewGetUserRolesLogic(context.Background(), svcCtx).GetUserRoles(testRequest(), &types.UserPath{UserId: "usr-target"})
	if err != nil {
		t.Fatalf("GetUserRoles() error = %v", err)
	}
	if rolesResp.UserId != "usr-target" || len(rolesResp.Roles) != 1 {
		t.Fatalf("GetUserRoles() response = %+v, want one role for target user", rolesResp)
	}
	role := rolesResp.Roles[0]
	if role.Id != "ra-service-env" || role.ServiceName != "whatsapp_inbox" || role.EnvironmentName != "mt-dev-analytics" || role.GrantedAt != "2026-05-11T10:30:00Z" {
		t.Fatalf("mapped role = %+v, want service environment role", role)
	}
}

type fakeRepositories struct {
	auth  repository.AuthSessionRepository
	users repository.UserRepository
	audit repository.AuditRepository
}

func (f fakeRepositories) AuthSessions() repository.AuthSessionRepository { return f.auth }
func (f fakeRepositories) Registry() repository.RegistryRepository        { return nil }
func (f fakeRepositories) Requests() repository.RequestRepository         { return nil }
func (f fakeRepositories) SecretViews() repository.SecretViewRepository   { return nil }
func (f fakeRepositories) Audit() repository.AuditRepository              { return f.audit }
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

	userByID db.User

	updateUserParams  []db.UpdateUserProfileAndStatusParams
	updateUserResult  db.User
	updateAuditEvents []db.CreateAuditEventParams
	updateAuditErr    error

	roles []db.RoleAssignment

	revokeRoleParams   []db.RevokeActiveRoleAssignmentsForUserParams
	createRoleParams   []db.CreateRoleAssignmentParams
	replaceAuditEvents []db.CreateAuditEventParams

	replaceCreateErrAt int
	replaceCreateErr   error
	replaceAuditErr    error
}

var _ repository.UserRepository = (*fakeUserRepository)(nil)

func (f *fakeUserRepository) ListUsers(context.Context) ([]db.User, error) {
	return f.users, nil
}

func (f *fakeUserRepository) GetUserByID(_ context.Context, id string) (db.User, error) {
	if f.userByID.ID != "" {
		return f.userByID, nil
	}
	return testUser(id, "target@example.test", "dev"), nil
}

func (f *fakeUserRepository) UpdateUserProfileAndStatus(_ context.Context, arg db.UpdateUserProfileAndStatusParams) (db.User, error) {
	f.updateUserParams = append(f.updateUserParams, arg)
	if f.updateUserResult.ID != "" {
		return f.updateUserResult, nil
	}
	updated := testUser(arg.ID, "target@example.test", "dev")
	if arg.DisplayName.Valid {
		updated.DisplayName = arg.DisplayName.String
	}
	if arg.Status.Valid {
		updated.Status = arg.Status.String
	}
	return updated, nil
}

func (f *fakeUserRepository) UpdateUserProfileAndStatusWithAudit(_ context.Context, arg repository.UpdateUserProfileAndStatusWithAuditParams) (db.User, error) {
	if f.updateAuditErr != nil {
		return db.User{}, f.updateAuditErr
	}
	updated := f.updateUserResult
	if updated.ID == "" {
		updated = testUser(arg.Update.ID, "target@example.test", "dev")
		if arg.Update.DisplayName.Valid {
			updated.DisplayName = arg.Update.DisplayName.String
		}
		if arg.Update.Status.Valid {
			updated.Status = arg.Update.Status.String
		}
	}
	f.updateUserParams = append(f.updateUserParams, arg.Update)
	f.updateAuditEvents = append(f.updateAuditEvents, arg.AuditEvent)
	return updated, nil
}

func (f *fakeUserRepository) ListActiveRoleAssignmentsForUser(context.Context, string) ([]db.RoleAssignment, error) {
	return f.roles, nil
}

func (f *fakeUserRepository) RevokeActiveRoleAssignmentsForUser(_ context.Context, arg db.RevokeActiveRoleAssignmentsForUserParams) error {
	f.revokeRoleParams = append(f.revokeRoleParams, arg)
	return nil
}

func (f *fakeUserRepository) CreateRoleAssignment(_ context.Context, arg db.CreateRoleAssignmentParams) (db.RoleAssignment, error) {
	f.createRoleParams = append(f.createRoleParams, arg)
	created := db.RoleAssignment{
		ID:              arg.ID,
		UserID:          arg.UserID,
		Role:            arg.Role,
		ScopeType:       arg.ScopeType,
		ServiceName:     arg.ServiceName,
		EnvironmentName: arg.EnvironmentName,
		GrantedBy:       arg.GrantedBy,
		GrantedAt:       arg.GrantedAt,
	}
	f.roles = append(f.roles, created)
	return created, nil
}

func (f *fakeUserRepository) ReplaceUserRoleAssignments(_ context.Context, arg repository.ReplaceUserRoleAssignmentsParams) ([]db.RoleAssignment, error) {
	f.revokeRoleParams = append(f.revokeRoleParams, db.RevokeActiveRoleAssignmentsForUserParams{
		UserID:    arg.UserID,
		RevokedAt: arg.RevokedAt,
	})
	for idx, role := range arg.Roles {
		if f.replaceCreateErr != nil && idx == f.replaceCreateErrAt {
			return nil, f.replaceCreateErr
		}
		f.createRoleParams = append(f.createRoleParams, role)
	}
	if f.replaceAuditErr != nil {
		return nil, f.replaceAuditErr
	}
	f.replaceAuditEvents = append(f.replaceAuditEvents, arg.AuditEvent)
	replaced := make([]db.RoleAssignment, 0, len(arg.Roles))
	for _, role := range arg.Roles {
		replaced = append(replaced, db.RoleAssignment{
			ID:              role.ID,
			UserID:          role.UserID,
			Role:            role.Role,
			ScopeType:       role.ScopeType,
			ServiceName:     role.ServiceName,
			EnvironmentName: role.EnvironmentName,
			GrantedBy:       role.GrantedBy,
			GrantedAt:       role.GrantedAt,
		})
	}
	f.roles = replaced
	return replaced, nil
}

type fakeAuditRepository struct {
	createAuditEventParams []db.CreateAuditEventParams
	createAuditEventErr    error
}

var _ repository.AuditRepository = (*fakeAuditRepository)(nil)

func (f *fakeAuditRepository) CreateAuditEvent(_ context.Context, arg db.CreateAuditEventParams) (db.AuditEvent, error) {
	f.createAuditEventParams = append(f.createAuditEventParams, arg)
	if f.createAuditEventErr != nil {
		return db.AuditEvent{}, f.createAuditEventErr
	}
	return db.AuditEvent{ID: arg.ID}, nil
}

func (f *fakeAuditRepository) ListAuditEventsForRequest(context.Context, pgtype.Text) ([]db.AuditEvent, error) {
	return nil, nil
}

func testServiceContext(actorRole string, usersRepo repository.UserRepository, auditRepo repository.AuditRepository) *svc.ServiceContext {
	authRepo := &fakeAuthSessionRepository{activeSession: db.GetActiveSessionByHashRow{
		ID:             "ses-001",
		UserID:         "usr-actor",
		CsrfSecretHash: "csrf-secret-hash",
		ExpiresAt:      timestamptz(time.Date(2026, 5, 12, 10, 0, 0, 0, time.UTC)),
		Email:          "actor@example.test",
		DisplayName:    "Actor User",
		Role:           actorRole,
		Status:         "active",
	}}
	repos := fakeRepositories{
		auth:  authRepo,
		users: usersRepo,
		audit: auditRepo,
	}
	auth := &authruntime.Runtime{
		Config: authruntime.Config{
			Enabled:           true,
			SessionCookieName: "cc_session",
			SessionTTLHours:   24,
		},
		Sessions: &authruntime.SessionManager{
			Config: authruntime.Config{SessionCookieName: "cc_session", SessionTTLHours: 24},
			Repo:   repos.AuthSessions(),
		},
	}
	return &svc.ServiceContext{
		Repositories: repos,
		Auth:         auth,
	}
}

func testRequest() *http.Request {
	req := httptest.NewRequest(http.MethodGet, "/api/v1/users", nil)
	req.AddCookie(&http.Cookie{Name: "cc_session", Value: "raw-session-token"})
	return req
}

func testUser(id, email, role string) db.User {
	return db.User{
		ID:           id,
		Email:        email,
		DisplayName:  "User " + id,
		Role:         role,
		Status:       "active",
		CreatedFrom:  "google_sso",
		FirstLoginAt: timestamptz(time.Date(2026, 5, 10, 8, 0, 0, 0, time.UTC)),
		LastLoginAt:  timestamptz(time.Date(2026, 5, 11, 8, 0, 0, 0, time.UTC)),
	}
}

func text(value string) pgtype.Text {
	return pgtype.Text{String: value, Valid: value != ""}
}

func timestamptz(value time.Time) pgtype.Timestamptz {
	return pgtype.Timestamptz{Time: value.UTC(), Valid: true}
}
