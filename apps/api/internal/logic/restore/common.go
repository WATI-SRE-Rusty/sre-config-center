package restore

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/wati/config-center/apps/api/internal/authruntime"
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

func repositories(svcCtx *svc.ServiceContext) (repository.RegistryRepository, repository.UserRepository, repository.VersionRepository, repository.RestoreRepository, error) {
	if svcCtx == nil || svcCtx.Repositories == nil {
		return nil, nil, nil, nil, ErrRepositoryUnavailable
	}
	registry := svcCtx.Repositories.Registry()
	users := svcCtx.Repositories.Users()
	versions := svcCtx.Repositories.Versions()
	restoreJobs := svcCtx.Repositories.RestoreJobs()
	if registry == nil || users == nil || versions == nil || restoreJobs == nil {
		return nil, nil, nil, nil, ErrRepositoryUnavailable
	}
	return registry, users, versions, restoreJobs, nil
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
