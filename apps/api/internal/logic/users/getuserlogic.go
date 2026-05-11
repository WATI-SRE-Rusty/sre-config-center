// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.1

package users

import (
	"context"
	"net/http"

	"github.com/wati/config-center/apps/api/internal/svc"
	"github.com/wati/config-center/apps/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetUserLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetUserLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetUserLogic {
	return &GetUserLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetUserLogic) GetUser(r *http.Request, req *types.UserPath) (resp *types.UserResponse, err error) {
	actor, err := currentActor(l.svcCtx, r)
	if err != nil {
		return nil, err
	}
	if err := requireManageUsers(actor); err != nil {
		return nil, err
	}
	if req == nil || req.UserId == "" {
		return nil, ErrInvalidRequest
	}

	repo, err := usersRepository(l.svcCtx)
	if err != nil {
		return nil, err
	}
	user, err := repo.GetUserByID(l.ctx, req.UserId)
	if err != nil {
		return nil, err
	}
	return &types.UserResponse{User: userSummaryFromDB(user)}, nil
}
