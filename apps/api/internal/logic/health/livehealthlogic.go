// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.1

package health

import (
	"context"

	"github.com/wati/config-center/apps/api/internal/svc"
	"github.com/wati/config-center/apps/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type LiveHealthLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewLiveHealthLogic(ctx context.Context, svcCtx *svc.ServiceContext) *LiveHealthLogic {
	return &LiveHealthLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *LiveHealthLogic) LiveHealth() (resp *types.HealthResponse, err error) {
	return &types.HealthResponse{Status: "ok", Checks: map[string]string{"process": "ok"}}, nil
}
