// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.1

package registry

import (
	"context"
	"net/http"

	"github.com/wati/config-center/apps/api/internal/repository/db"
	"github.com/wati/config-center/apps/api/internal/svc"
	"github.com/wati/config-center/apps/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type ListEnvironmentSourcesLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewListEnvironmentSourcesLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListEnvironmentSourcesLogic {
	return &ListEnvironmentSourcesLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *ListEnvironmentSourcesLogic) ListEnvironmentSources(r *http.Request, req *types.EnvironmentPath) (resp *types.SourceListResponse, err error) {
	actor, err := currentActor(l.svcCtx, r)
	if err != nil {
		return nil, err
	}
	registryRepo, usersRepo, err := registryRepositories(l.svcCtx)
	if err != nil {
		return nil, err
	}
	service, err := registryRepo.GetActiveServiceByName(l.ctx, req.ServiceName)
	if err != nil {
		return nil, mapRegistryError(err)
	}
	environment, err := registryRepo.GetActiveEnvironmentByName(l.ctx, db.GetActiveEnvironmentByNameParams{
		ServiceID: service.ID,
		Name:      req.EnvironmentName,
	})
	if err != nil {
		return nil, mapRegistryError(err)
	}
	assignments, err := usersRepo.ListActiveRoleAssignmentsForUser(l.ctx, actor.UserID)
	if err != nil {
		return nil, ErrRepositoryUnavailable
	}
	if !hasScopeAccess(assignments, service, environment) {
		return nil, ErrPermissionDenied
	}
	sources, err := registryRepo.ListActiveSourcesByScope(l.ctx, db.ListActiveSourcesByScopeParams{
		ServiceID:     service.ID,
		EnvironmentID: environment.ID,
	})
	if err != nil {
		return nil, ErrRepositoryUnavailable
	}

	resp = &types.SourceListResponse{
		Service:     mapService(service),
		Environment: mapEnvironment(environment, int64(len(sources))),
		Sources:     make([]types.SourceSummary, 0, len(sources)),
	}
	for _, source := range sources {
		fragments, err := registryRepo.ListFragmentsBySource(l.ctx, source.ID)
		if err != nil {
			return nil, ErrRepositoryUnavailable
		}
		resp.Sources = append(resp.Sources, mapSource(source, int64(len(fragments))))
	}
	return resp, nil
}
