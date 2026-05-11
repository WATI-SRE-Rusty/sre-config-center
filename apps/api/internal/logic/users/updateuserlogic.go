// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.1

package users

import (
	"context"
	"net/http"

	"github.com/wati/config-center/apps/api/internal/repository"
	"github.com/wati/config-center/apps/api/internal/svc"
	"github.com/wati/config-center/apps/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type UpdateUserLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewUpdateUserLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdateUserLogic {
	return &UpdateUserLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *UpdateUserLogic) UpdateUser(r *http.Request, req *types.UpdateUserRequest) (resp *types.UserResponse, err error) {
	actor, err := currentActor(l.svcCtx, r)
	if err != nil {
		return nil, err
	}
	if err := requireManageUsers(actor); err != nil {
		return nil, err
	}
	params, err := updateUserParams(req)
	if err != nil {
		return nil, err
	}
	auditEvent, err := auditEventParams(r, actor, "user.updated", map[string]any{
		"target_user_id": req.UserId,
		"status":         req.Status,
	})
	if err != nil {
		return nil, err
	}

	repo, err := usersRepository(l.svcCtx)
	if err != nil {
		return nil, err
	}
	user, err := repo.UpdateUserProfileAndStatusWithAudit(l.ctx, repository.UpdateUserProfileAndStatusWithAuditParams{
		Update:     params,
		AuditEvent: auditEvent,
	})
	if err != nil {
		return nil, err
	}
	return &types.UserResponse{User: userSummaryFromDB(user)}, nil
}
