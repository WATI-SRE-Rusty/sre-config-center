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

type ListServicesLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewListServicesLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListServicesLogic {
	return &ListServicesLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *ListServicesLogic) ListServices(r *http.Request) (resp *types.ServiceListResponse, err error) {
	if _, err := currentActor(l.svcCtx, r); err != nil {
		return nil, err
	}
	registryRepo, _, err := registryRepositories(l.svcCtx)
	if err != nil {
		return nil, err
	}
	services, err := registryRepo.ListActiveServices(l.ctx)
	if err != nil {
		return nil, ErrRepositoryUnavailable
	}

	resp = &types.ServiceListResponse{Services: make([]types.ServiceSummary, 0, len(services))}
	for _, service := range services {
		resp.Services = append(resp.Services, mapService(service))
	}
	return resp, nil
}
