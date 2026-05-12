// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.1

package versions

import (
	"context"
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

	"github.com/zeromicro/go-zero/core/logx"
)

type ListSourceVersionsLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

var (
	ErrInvalidRequest         = errors.New("invalid request")
	ErrUnauthenticated        = errors.New("unauthenticated")
	ErrPermissionDenied       = errors.New("permission denied")
	ErrNotFound               = errors.New("not found")
	ErrAuthRuntimeUnavailable = errors.New("auth runtime is unavailable")
	ErrRepositoryUnavailable  = errors.New("repository is unavailable")
)

func NewListSourceVersionsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListSourceVersionsLogic {
	return &ListSourceVersionsLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *ListSourceVersionsLogic) ListSourceVersions(r *http.Request, req *types.SourceVersionsPath) (resp *types.SourceVersionListResponse, err error) {
	if req == nil || strings.TrimSpace(req.SourceId) == "" {
		return nil, ErrInvalidRequest
	}
	actor, err := currentActor(l.svcCtx, r)
	if err != nil {
		return nil, err
	}
	registry, users, versions, err := repositories(l.svcCtx)
	if err != nil {
		return nil, err
	}
	source, err := registry.GetActiveSourceByID(l.ctx, req.SourceId)
	if err != nil {
		return nil, mapRepositoryError(err)
	}
	if err := requireSourceAccess(l.ctx, registry, users, actor, source); err != nil {
		return nil, err
	}
	rows, err := versions.ListSourceVersions(l.ctx, source.ID)
	if err != nil {
		return nil, ErrRepositoryUnavailable
	}
	out := make([]types.SourceVersionInfo, 0, len(rows))
	for _, row := range rows {
		out = append(out, mapVersion(row))
	}
	return &types.SourceVersionListResponse{Versions: out}, nil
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

func repositories(svcCtx *svc.ServiceContext) (repository.RegistryRepository, repository.UserRepository, repository.VersionRepository, error) {
	if svcCtx == nil || svcCtx.Repositories == nil {
		return nil, nil, nil, ErrRepositoryUnavailable
	}
	registry := svcCtx.Repositories.Registry()
	users := svcCtx.Repositories.Users()
	versions := svcCtx.Repositories.Versions()
	if registry == nil || users == nil || versions == nil {
		return nil, nil, nil, ErrRepositoryUnavailable
	}
	return registry, users, versions, nil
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

func mapRepositoryError(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	return ErrRepositoryUnavailable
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
