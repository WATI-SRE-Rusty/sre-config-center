// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.1

package health

import (
	"context"

	"github.com/wati/config-center/apps/api/internal/svc"
	"github.com/wati/config-center/apps/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type ReadyHealthLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewReadyHealthLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ReadyHealthLogic {
	return &ReadyHealthLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *ReadyHealthLogic) ReadyHealth() (resp *types.HealthResponse, err error) {
	checks := l.svcCtx.Ready(l.ctx)
	status := "ok"
	for _, value := range checks {
		if value == "failed" {
			status = "unhealthy"
			break
		}
	}
	return &types.HealthResponse{Status: status, Checks: checks}, nil
}
