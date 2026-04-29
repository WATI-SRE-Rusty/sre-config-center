// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.1

package auth

import (
	"context"

	"github.com/wati/config-center/apps/api/internal/svc"
	"github.com/wati/config-center/apps/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetCsrfLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetCsrfLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetCsrfLogic {
	return &GetCsrfLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetCsrfLogic) GetCsrf() (resp *types.CsrfResponse, err error) {
	// todo: add your logic here and delete this line

	return
}
