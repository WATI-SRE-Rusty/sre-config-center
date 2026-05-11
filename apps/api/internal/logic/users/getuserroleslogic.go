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

type GetUserRolesLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetUserRolesLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetUserRolesLogic {
	return &GetUserRolesLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetUserRolesLogic) GetUserRoles(r *http.Request, req *types.UserPath) (resp *types.UserRolesResponse, err error) {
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
	roles, err := repo.ListActiveRoleAssignmentsForUser(l.ctx, req.UserId)
	if err != nil {
		return nil, err
	}

	resp = &types.UserRolesResponse{UserId: req.UserId, Roles: make([]types.RoleAssignmentInfo, 0, len(roles))}
	for _, role := range roles {
		resp.Roles = append(resp.Roles, roleAssignmentInfoFromDB(role))
	}
	return resp, nil
}
