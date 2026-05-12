// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.1

package health

import (
	"context"
	"time"

	"github.com/wati/config-center/apps/api/internal/svc"
	"github.com/wati/config-center/apps/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetMetricsLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetMetricsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetMetricsLogic {
	return &GetMetricsLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetMetricsLogic) GetMetrics() (resp *types.MetricsResponse, err error) {
	snapshot := l.svcCtx.Metrics.Snapshot(time.Now().UTC())
	return &types.MetricsResponse{
		UptimeSeconds:       snapshot.UptimeSeconds,
		RequestsTotal:       snapshot.RequestsTotal,
		SecretViewsTotal:    snapshot.SecretViewsTotal,
		SourceVersionsTotal: snapshot.SourceVersionsTotal,
		RestoreJobsTotal:    snapshot.RestoreJobsTotal,
	}, nil
}
