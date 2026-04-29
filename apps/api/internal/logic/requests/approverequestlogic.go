// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.1

package requests

import (
	"context"

	"github.com/wati/config-center/apps/api/internal/svc"
	"github.com/wati/config-center/apps/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type ApproveRequestLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewApproveRequestLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ApproveRequestLogic {
	return &ApproveRequestLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *ApproveRequestLogic) ApproveRequest(req *types.RequestDecisionRequest) (resp *types.RequestResponse, err error) {
	// todo: add your logic here and delete this line

	return
}
