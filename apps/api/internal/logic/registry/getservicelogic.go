// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.1

package registry

import (
	"context"
	"net/http"

	"github.com/wati/config-center/apps/api/internal/svc"
	"github.com/wati/config-center/apps/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetServiceLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetServiceLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetServiceLogic {
	return &GetServiceLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetServiceLogic) GetService(r *http.Request, req *types.ServicePath) (resp *types.ServiceResponse, err error) {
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
	environments, err := registryRepo.ListActiveEnvironmentsByService(l.ctx, service.ID)
	if err != nil {
		return nil, ErrRepositoryUnavailable
	}
	assignments, err := usersRepo.ListActiveRoleAssignmentsForUser(l.ctx, actor.UserID)
	if err != nil {
		return nil, ErrRepositoryUnavailable
	}
	visible, err := visibleEnvironments(l.ctx, registryRepo, assignments, service, environments)
	if err != nil {
		return nil, err
	}

	resp = &types.ServiceResponse{
		Service:      mapService(service),
		Environments: make([]types.EnvironmentSummary, 0, len(visible)),
	}
	for _, item := range visible {
		resp.Environments = append(resp.Environments, mapEnvironment(item.environment, item.sourceCount))
	}
	return resp, nil
}
