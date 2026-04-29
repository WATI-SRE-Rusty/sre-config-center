// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.1

package policy

import (
	"context"

	"github.com/wati/config-center/apps/api/internal/svc"
	"github.com/wati/config-center/apps/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type EvaluatePolicyLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewEvaluatePolicyLogic(ctx context.Context, svcCtx *svc.ServiceContext) *EvaluatePolicyLogic {
	return &EvaluatePolicyLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *EvaluatePolicyLogic) EvaluatePolicy(req *types.PolicyEvaluateRequest) (resp *types.PolicyEvaluateResponse, err error) {
	// todo: add your logic here and delete this line

	return
}
