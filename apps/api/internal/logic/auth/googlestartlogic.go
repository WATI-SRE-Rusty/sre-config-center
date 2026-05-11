// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.1

package auth

import (
	"context"
	"net/http"

	"github.com/wati/config-center/apps/api/internal/svc"
	"github.com/zeromicro/go-zero/core/logx"
)

type GoogleStartLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGoogleStartLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GoogleStartLogic {
	return &GoogleStartLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GoogleStartLogic) GoogleStart(w http.ResponseWriter, r *http.Request) error {
	runtime, err := authRuntime(l.svcCtx)
	if err != nil {
		return err
	}
	return runtime.Start(w, r)
}
