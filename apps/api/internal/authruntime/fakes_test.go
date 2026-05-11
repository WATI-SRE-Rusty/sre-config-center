package authruntime

import (
	"context"

	"github.com/wati/config-center/apps/api/internal/repository"
	"github.com/wati/config-center/apps/api/internal/repository/db"
)

type fakeAuthSessionRepository struct {
	getUserByEmailResult db.User
	getUserByEmailErr    error

	upsertGoogleUserParams []db.UpsertGoogleUserParams
	upsertGoogleUserResult db.User
	upsertGoogleUserErr    error

	createRoleAssignmentParams []db.CreateRoleAssignmentParams
	createRoleAssignmentErr    error

	activeRoleAssignments []db.RoleAssignment
	listRolesErr          error

	createSessionParams []db.CreateSessionParams
	createSessionErr    error

	getActiveSessionByHashParams []db.GetActiveSessionByHashParams
	getActiveSessionByHashResult db.GetActiveSessionByHashRow
	getActiveSessionByHashErr    error

	touchSessionLastSeenParams []db.TouchSessionLastSeenParams
	touchSessionLastSeenErr    error

	revokeSessionByHashParams []db.RevokeSessionByHashParams
	revokeSessionByHashErr    error
}

var _ repository.AuthSessionRepository = (*fakeAuthSessionRepository)(nil)

func (f *fakeAuthSessionRepository) GetUserByEmail(ctx context.Context, email string) (db.User, error) {
	return f.getUserByEmailResult, f.getUserByEmailErr
}

func (f *fakeAuthSessionRepository) UpsertGoogleUser(ctx context.Context, arg db.UpsertGoogleUserParams) (db.User, error) {
	f.upsertGoogleUserParams = append(f.upsertGoogleUserParams, arg)
	if f.upsertGoogleUserErr != nil {
		return db.User{}, f.upsertGoogleUserErr
	}
	if f.upsertGoogleUserResult.ID != "" {
		return f.upsertGoogleUserResult, nil
	}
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

func (f *fakeAuthSessionRepository) CreateRoleAssignment(ctx context.Context, arg db.CreateRoleAssignmentParams) (db.RoleAssignment, error) {
	f.createRoleAssignmentParams = append(f.createRoleAssignmentParams, arg)
	if f.createRoleAssignmentErr != nil {
		return db.RoleAssignment{}, f.createRoleAssignmentErr
	}
	return db.RoleAssignment{
		ID:              arg.ID,
		UserID:          arg.UserID,
		Role:            arg.Role,
		ScopeType:       arg.ScopeType,
		ServiceName:     arg.ServiceName,
		EnvironmentName: arg.EnvironmentName,
		GrantedBy:       arg.GrantedBy,
		GrantedAt:       arg.GrantedAt,
	}, nil
}

func (f *fakeAuthSessionRepository) ListActiveRoleAssignmentsByUser(ctx context.Context, userID string) ([]db.RoleAssignment, error) {
	if f.listRolesErr != nil {
		return nil, f.listRolesErr
	}
	return f.activeRoleAssignments, nil
}

func (f *fakeAuthSessionRepository) CreateSession(ctx context.Context, arg db.CreateSessionParams) (db.Session, error) {
	f.createSessionParams = append(f.createSessionParams, arg)
	if f.createSessionErr != nil {
		return db.Session{}, f.createSessionErr
	}
	return db.Session{
		ID:             arg.ID,
		UserID:         arg.UserID,
		SessionHash:    arg.SessionHash,
		CsrfSecretHash: arg.CsrfSecretHash,
		IpAddress:      arg.IpAddress,
		UserAgent:      arg.UserAgent,
		CreatedAt:      arg.CreatedAt,
		LastSeenAt:     arg.CreatedAt,
		ExpiresAt:      arg.ExpiresAt,
	}, nil
}

func (f *fakeAuthSessionRepository) GetActiveSessionByHash(ctx context.Context, arg db.GetActiveSessionByHashParams) (db.GetActiveSessionByHashRow, error) {
	f.getActiveSessionByHashParams = append(f.getActiveSessionByHashParams, arg)
	return f.getActiveSessionByHashResult, f.getActiveSessionByHashErr
}

func (f *fakeAuthSessionRepository) TouchSessionLastSeen(ctx context.Context, arg db.TouchSessionLastSeenParams) error {
	f.touchSessionLastSeenParams = append(f.touchSessionLastSeenParams, arg)
	return f.touchSessionLastSeenErr
}

func (f *fakeAuthSessionRepository) RevokeSessionByHash(ctx context.Context, arg db.RevokeSessionByHashParams) error {
	f.revokeSessionByHashParams = append(f.revokeSessionByHashParams, arg)
	return f.revokeSessionByHashErr
}
