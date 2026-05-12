package restore

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/wati/config-center/apps/api/internal/authruntime"
	policydomain "github.com/wati/config-center/apps/api/internal/domain/policy"
	"github.com/wati/config-center/apps/api/internal/repository"
	"github.com/wati/config-center/apps/api/internal/repository/db"
	"github.com/wati/config-center/apps/api/internal/svc"
	"github.com/wati/config-center/apps/api/internal/types"
)

var (
	ErrInvalidRequest         = errors.New("invalid request")
	ErrUnauthenticated        = errors.New("unauthenticated")
	ErrPermissionDenied       = errors.New("permission denied")
	ErrNotFound               = errors.New("not found")
	ErrAuthRuntimeUnavailable = errors.New("auth runtime is unavailable")
	ErrRepositoryUnavailable  = errors.New("repository is unavailable")
)

var now = time.Now

var newID = func(prefix string) string {
	return fmt.Sprintf("%s_%d", prefix, time.Now().UnixNano())
}

func newRequestNo(t time.Time) string {
	return fmt.Sprintf("REQ-%d", t.UTC().Unix())
}

func currentActor(svcCtx *svc.ServiceContext, req *http.Request) (authruntime.Actor, error) {
	if svcCtx == nil || svcCtx.Auth == nil {
		return authruntime.Actor{}, ErrAuthRuntimeUnavailable
	}
	actor, err := svcCtx.Auth.CurrentActor(req)
	if err != nil {
		if errors.Is(err, authruntime.ErrUserSuspended) {
			return authruntime.Actor{}, ErrPermissionDenied
		}
		if errors.Is(err, pgx.ErrNoRows) || strings.Contains(err.Error(), "session cookie is required") {
			return authruntime.Actor{}, ErrUnauthenticated
		}
		return authruntime.Actor{}, err
	}
	return actor, nil
}

func repositories(svcCtx *svc.ServiceContext) (repository.RegistryRepository, repository.UserRepository, repository.RequestRepository, repository.AuditRepository, repository.VersionRepository, repository.RestoreRepository, error) {
	if svcCtx == nil || svcCtx.Repositories == nil {
		return nil, nil, nil, nil, nil, nil, ErrRepositoryUnavailable
	}
	registry := svcCtx.Repositories.Registry()
	users := svcCtx.Repositories.Users()
	requests := svcCtx.Repositories.Requests()
	audit := svcCtx.Repositories.Audit()
	versions := svcCtx.Repositories.Versions()
	restoreJobs := svcCtx.Repositories.RestoreJobs()
	if registry == nil || users == nil || requests == nil || audit == nil || versions == nil || restoreJobs == nil {
		return nil, nil, nil, nil, nil, nil, ErrRepositoryUnavailable
	}
	return registry, users, requests, audit, versions, restoreJobs, nil
}

func requireSourceAccess(ctx context.Context, registry repository.RegistryRepository, users repository.UserRepository, actor authruntime.Actor, source db.Source) error {
	service, environment, err := resolveScopeByID(ctx, registry, source.ServiceID, source.EnvironmentID)
	if err != nil {
		return err
	}
	assignments, err := users.ListActiveRoleAssignmentsForUser(ctx, actor.UserID)
	if err != nil {
		return ErrRepositoryUnavailable
	}
	for _, assignment := range assignments {
		switch assignment.ScopeType {
		case "global":
			return nil
		case "service":
			if assignment.ServiceName.Valid && assignment.ServiceName.String == service.Name {
				return nil
			}
		case "service_environment":
			if assignment.ServiceName.Valid && assignment.ServiceName.String == service.Name &&
				assignment.EnvironmentName.Valid && assignment.EnvironmentName.String == environment.Name {
				return nil
			}
		}
	}
	return ErrPermissionDenied
}

func resolveScopeByID(ctx context.Context, registry repository.RegistryRepository, serviceID string, environmentID string) (db.Service, db.Environment, error) {
	services, err := registry.ListActiveServices(ctx)
	if err != nil {
		return db.Service{}, db.Environment{}, ErrRepositoryUnavailable
	}
	for _, service := range services {
		if service.ID != serviceID {
			continue
		}
		environments, err := registry.ListActiveEnvironmentsByService(ctx, service.ID)
		if err != nil {
			return db.Service{}, db.Environment{}, ErrRepositoryUnavailable
		}
		for _, environment := range environments {
			if environment.ID == environmentID {
				return service, environment, nil
			}
		}
	}
	return db.Service{}, db.Environment{}, ErrNotFound
}

func resolveScope(ctx context.Context, registry repository.RegistryRepository, serviceName string, environmentName string) (db.Service, db.Environment, error) {
	service, err := registry.GetActiveServiceByName(ctx, serviceName)
	if err != nil {
		return db.Service{}, db.Environment{}, mapRepositoryError(err)
	}
	environment, err := registry.GetActiveEnvironmentByName(ctx, db.GetActiveEnvironmentByNameParams{
		ServiceID: service.ID,
		Name:      environmentName,
	})
	if err != nil {
		return db.Service{}, db.Environment{}, mapRepositoryError(err)
	}
	return service, environment, nil
}

func selectedScopedRole(actor authruntime.Actor, assignments []db.RoleAssignment, service db.Service, environment db.Environment) (policydomain.Role, bool) {
	type match struct {
		role        policydomain.Role
		specificity int
	}
	best := match{}
	for _, assignment := range assignments {
		specificity, ok := assignmentSpecificity(assignment, service, environment)
		if !ok || specificity <= best.specificity {
			continue
		}
		best = match{role: policydomain.Role(assignment.Role), specificity: specificity}
	}
	if best.specificity > 0 {
		return best.role, true
	}
	if actor.Role != "" {
		return policydomain.Role(actor.Role), false
	}
	return policydomain.RoleDev, false
}

func assignmentSpecificity(assignment db.RoleAssignment, service db.Service, environment db.Environment) (int, bool) {
	switch assignment.ScopeType {
	case "global":
		return 1, true
	case "service":
		return 2, assignment.ServiceName.Valid && assignment.ServiceName.String == service.Name
	case "service_environment":
		return 3, assignment.ServiceName.Valid && assignment.ServiceName.String == service.Name &&
			assignment.EnvironmentName.Valid && assignment.EnvironmentName.String == environment.Name
	default:
		return 0, false
	}
}

func evaluatePolicy(actorRole policydomain.Role, environment db.Environment, hasAccess bool) policydomain.Output {
	return policydomain.Evaluate(policydomain.Input{
		ActorRole:       actorRole,
		Action:          policydomain.ActionRestore,
		Stage:           policydomain.Stage(environment.Stage),
		IsQAEnvironment: environment.IsQaEnvironment,
		HasScopeAccess:  hasAccess,
		RequestType:     policydomain.RequestTypeRestore,
	})
}

func mapVersion(version db.SourceVersion) types.SourceVersionInfo {
	return types.SourceVersionInfo{
		Id:             version.ID,
		SourceId:       version.SourceID,
		VersionNo:      version.VersionNo,
		NativeRevision: version.NativeRevision,
		SnapshotId:     textValue(version.SnapshotID),
		CreatedAt:      timeValue(version.CreatedAt).Format(time.RFC3339),
	}
}

func restoreMetadata(req *types.RestoreRequestBody) ([]byte, error) {
	body, err := json.Marshal(map[string]string{
		"from_version_id":   req.FromVersionId,
		"target_version_id": req.TargetVersionId,
	})
	if err != nil {
		return nil, err
	}
	return body, nil
}

func nullableText(value string) pgtype.Text {
	value = strings.TrimSpace(value)
	if value == "" {
		return pgtype.Text{}
	}
	return pgtype.Text{String: value, Valid: true}
}

func textValue(value pgtype.Text) string {
	if !value.Valid {
		return ""
	}
	return value.String
}

func timeValue(value pgtype.Timestamptz) time.Time {
	if !value.Valid {
		return time.Time{}
	}
	return value.Time.UTC()
}

func nullableTimestamptz(value time.Time) pgtype.Timestamptz {
	if value.IsZero() {
		return pgtype.Timestamptz{}
	}
	return pgtype.Timestamptz{Time: value.UTC(), Valid: true}
}

func mapRepositoryError(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	return ErrRepositoryUnavailable
}
