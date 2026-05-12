package repository

import (
	"context"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/wati/config-center/apps/api/internal/repository/db"
)

type Repositories interface {
	AuthSessions() AuthSessionRepository
	Registry() RegistryRepository
	Requests() RequestRepository
	SecretViews() SecretViewRepository
	Audit() AuditRepository
	Versions() VersionRepository
	RestoreJobs() RestoreRepository
	Users() UserRepository
}

type AuthSessionRepository interface {
	GetUserByEmail(ctx context.Context, email string) (db.User, error)
	UpsertGoogleUser(ctx context.Context, arg db.UpsertGoogleUserParams) (db.User, error)
	CreateRoleAssignment(ctx context.Context, arg db.CreateRoleAssignmentParams) (db.RoleAssignment, error)
	ListActiveRoleAssignmentsByUser(ctx context.Context, userID string) ([]db.RoleAssignment, error)
	CreateSession(ctx context.Context, arg db.CreateSessionParams) (db.Session, error)
	GetActiveSessionByHash(ctx context.Context, arg db.GetActiveSessionByHashParams) (db.GetActiveSessionByHashRow, error)
	TouchSessionLastSeen(ctx context.Context, arg db.TouchSessionLastSeenParams) error
	RevokeSessionByHash(ctx context.Context, arg db.RevokeSessionByHashParams) error
}

type RegistryRepository interface {
	ListActiveServices(ctx context.Context) ([]db.Service, error)
	GetActiveServiceByName(ctx context.Context, name string) (db.Service, error)
	ListActiveEnvironmentsByService(ctx context.Context, serviceID string) ([]db.Environment, error)
	GetActiveEnvironmentByName(ctx context.Context, arg db.GetActiveEnvironmentByNameParams) (db.Environment, error)
	ListActiveSourcesByScope(ctx context.Context, arg db.ListActiveSourcesByScopeParams) ([]db.Source, error)
	GetActiveSourceByID(ctx context.Context, id string) (db.Source, error)
	ListFragmentsBySource(ctx context.Context, sourceID string) ([]db.Fragment, error)
	GetFragmentByID(ctx context.Context, id string) (db.Fragment, error)
}

type RequestRepository interface {
	CountExecutingRequestsByScope(ctx context.Context, arg db.CountExecutingRequestsByScopeParams) (int64, error)
	CreateRequest(ctx context.Context, arg db.CreateRequestParams) (db.Request, error)
	GetRequestByID(ctx context.Context, id string) (db.Request, error)
	GetRequestByIdempotencyKey(ctx context.Context, arg db.GetRequestByIdempotencyKeyParams) (db.Request, error)
	ListRecentRequests(ctx context.Context, limit int32) ([]db.Request, error)
	UpdateRequestStatus(ctx context.Context, arg db.UpdateRequestStatusParams) (db.Request, error)
	StartRequestExecution(ctx context.Context, arg db.StartRequestExecutionParams) (db.Request, error)
	CreateRequestDecision(ctx context.Context, arg db.CreateRequestDecisionParams) (db.RequestDecision, error)
	CreateRequestStep(ctx context.Context, arg db.CreateRequestStepParams) (db.RequestStep, error)
	TransitionWithSecretViewGrant(ctx context.Context, arg TransitionWithSecretViewGrantParams) (db.Request, db.SecretView, error)
}

type SecretViewRepository interface {
	CreateSecretView(ctx context.Context, arg db.CreateSecretViewParams) (db.SecretView, error)
	GetSecretViewByID(ctx context.Context, id string) (db.SecretView, error)
	GetApprovedSecretViewForConsume(ctx context.Context, arg db.GetApprovedSecretViewForConsumeParams) (db.SecretView, error)
	MarkSecretViewConsumed(ctx context.Context, arg db.MarkSecretViewConsumedParams) (db.SecretView, error)
	UpdateSecretViewStatus(ctx context.Context, arg db.UpdateSecretViewStatusParams) (db.SecretView, error)
}

type AuditRepository interface {
	CreateAuditEvent(ctx context.Context, arg db.CreateAuditEventParams) (db.AuditEvent, error)
	ListAuditEventsForRequest(ctx context.Context, requestID pgtype.Text) ([]db.AuditEvent, error)
}

type VersionRepository interface {
	CreateSnapshot(ctx context.Context, arg db.CreateSnapshotParams) (db.Snapshot, error)
	CreateSourceVersion(ctx context.Context, arg db.CreateSourceVersionParams) (db.SourceVersion, error)
	GetSourceVersionByID(ctx context.Context, id string) (db.SourceVersion, error)
	GetLatestSourceVersionForSource(ctx context.Context, sourceID string) (db.SourceVersion, error)
	ListSourceVersions(ctx context.Context, sourceID string) ([]db.SourceVersion, error)
	SetSourceCurrentVersion(ctx context.Context, arg db.SetSourceCurrentVersionParams) error
}

type RestoreRepository interface {
	CreateRestoreJob(ctx context.Context, arg db.CreateRestoreJobParams) (db.RestoreJob, error)
	CreateRestoreRequestWithJob(ctx context.Context, arg CreateRestoreRequestWithJobParams) (db.Request, db.RestoreJob, error)
	GetRestoreJobByRequestID(ctx context.Context, requestID string) (db.RestoreJob, error)
	UpdateRestoreJobStatus(ctx context.Context, arg db.UpdateRestoreJobStatusParams) (db.RestoreJob, error)
}

type UserRepository interface {
	ListUsers(ctx context.Context) ([]db.User, error)
	GetUserByID(ctx context.Context, id string) (db.User, error)
	UpdateUserProfileAndStatus(ctx context.Context, arg db.UpdateUserProfileAndStatusParams) (db.User, error)
	UpdateUserProfileAndStatusWithAudit(ctx context.Context, arg UpdateUserProfileAndStatusWithAuditParams) (db.User, error)
	ListActiveRoleAssignmentsForUser(ctx context.Context, userID string) ([]db.RoleAssignment, error)
	RevokeActiveRoleAssignmentsForUser(ctx context.Context, arg db.RevokeActiveRoleAssignmentsForUserParams) error
	CreateRoleAssignment(ctx context.Context, arg db.CreateRoleAssignmentParams) (db.RoleAssignment, error)
	ReplaceUserRoleAssignments(ctx context.Context, arg ReplaceUserRoleAssignmentsParams) ([]db.RoleAssignment, error)
}

type UpdateUserProfileAndStatusWithAuditParams struct {
	Update     db.UpdateUserProfileAndStatusParams
	AuditEvent db.CreateAuditEventParams
}

type ReplaceUserRoleAssignmentsParams struct {
	UserID     string
	RevokedAt  pgtype.Timestamptz
	Roles      []db.CreateRoleAssignmentParams
	AuditEvent db.CreateAuditEventParams
}

type TransitionWithSecretViewGrantParams struct {
	Update          db.UpdateRequestStatusParams
	Decision        *db.CreateRequestDecisionParams
	Steps           []db.CreateRequestStepParams
	RequestAudit    db.CreateAuditEventParams
	SecretView      db.CreateSecretViewParams
	SecretViewAudit db.CreateAuditEventParams
}

type CreateRestoreRequestWithJobParams struct {
	Request    db.CreateRequestParams
	Step       db.CreateRequestStepParams
	AuditEvent db.CreateAuditEventParams
	RestoreJob db.CreateRestoreJobParams
}
