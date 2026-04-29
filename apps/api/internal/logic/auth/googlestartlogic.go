// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.1

package auth

import (
	"context"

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

func (l *GoogleStartLogic) GoogleStart() error {
	// todo: add your logic here and delete this line

	return nil
}
