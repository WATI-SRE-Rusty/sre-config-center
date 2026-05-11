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

type ListUsersLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewListUsersLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListUsersLogic {
	return &ListUsersLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *ListUsersLogic) ListUsers(req *http.Request) (resp *types.UserListResponse, err error) {
	actor, err := currentActor(l.svcCtx, req)
	if err != nil {
		return nil, err
	}
	if err := requireManageUsers(actor); err != nil {
		return nil, err
	}

	repo, err := usersRepository(l.svcCtx)
	if err != nil {
		return nil, err
	}
	dbUsers, err := repo.ListUsers(l.ctx)
	if err != nil {
		return nil, err
	}

	resp = &types.UserListResponse{Users: make([]types.UserSummary, 0, len(dbUsers))}
	for _, user := range dbUsers {
		resp.Users = append(resp.Users, userSummaryFromDB(user))
	}
	return resp, nil
}
