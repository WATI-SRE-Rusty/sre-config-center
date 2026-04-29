// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.1

package secretviews

import (
	"context"

	"github.com/wati/config-center/apps/api/internal/svc"
	"github.com/wati/config-center/apps/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type ConsumeSecretViewLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewConsumeSecretViewLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ConsumeSecretViewLogic {
	return &ConsumeSecretViewLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *ConsumeSecretViewLogic) ConsumeSecretView(req *types.SecretViewPath) (resp *types.SecretViewConsumeResponse, err error) {
	// todo: add your logic here and delete this line

	return
}
