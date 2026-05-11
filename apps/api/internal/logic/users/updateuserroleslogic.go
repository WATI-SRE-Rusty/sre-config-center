// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.1

package users

import (
	"context"
	"net/http"

	"github.com/wati/config-center/apps/api/internal/repository"
	"github.com/wati/config-center/apps/api/internal/repository/db"
	"github.com/wati/config-center/apps/api/internal/svc"
	"github.com/wati/config-center/apps/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type UpdateUserRolesLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewUpdateUserRolesLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdateUserRolesLogic {
	return &UpdateUserRolesLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *UpdateUserRolesLogic) UpdateUserRoles(r *http.Request, req *types.UpdateUserRolesRequest) (resp *types.UserRolesResponse, err error) {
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
	params := make([]db.CreateRoleAssignmentParams, 0, len(req.Roles))
	for _, role := range req.Roles {
		param, err := createRoleAssignmentParams(actor, req.UserId, role)
		if err != nil {
			return nil, err
		}
		params = append(params, param)
	}
	auditEvent, err := auditEventParams(r, actor, "user.roles_updated", map[string]any{
		"target_user_id": req.UserId,
		"role_count":     len(req.Roles),
		"reason":         req.Reason,
	})
	if err != nil {
		return nil, err
	}

	roles, err := repo.ReplaceUserRoleAssignments(l.ctx, repository.ReplaceUserRoleAssignmentsParams{
		UserID:     req.UserId,
		RevokedAt:  nullableTimestamptz(now()),
		Roles:      params,
		AuditEvent: auditEvent,
	})
	if err != nil {
		return nil, err
	}

	resp = &types.UserRolesResponse{UserId: req.UserId, Roles: make([]types.RoleAssignmentInfo, 0, len(roles))}
	for _, role := range roles {
		resp.Roles = append(resp.Roles, roleAssignmentInfoFromDB(role))
	}
	return resp, nil
}
