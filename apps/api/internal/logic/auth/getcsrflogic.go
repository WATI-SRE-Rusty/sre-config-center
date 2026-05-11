// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.1

package auth

import (
	"context"
	"net/http"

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

func (l *GetCsrfLogic) GetCsrf(r *http.Request) (resp *types.CsrfResponse, err error) {
	runtime, err := authRuntime(l.svcCtx)
	if err != nil {
		return nil, err
	}
	resp, err = runtime.GetCSRF(r)
	if err != nil {
		return nil, mapSessionError(err)
	}
	return resp, nil
}
