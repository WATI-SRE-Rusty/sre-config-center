// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.1

package requests

import (
	"context"
	"net/http"

	"github.com/wati/config-center/apps/api/internal/domain/requeststate"
	"github.com/wati/config-center/apps/api/internal/svc"
	"github.com/wati/config-center/apps/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type ApproveRequestLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewApproveRequestLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ApproveRequestLogic {
	return &ApproveRequestLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *ApproveRequestLogic) ApproveRequest(r *http.Request, req *types.RequestDecisionRequest) (resp *types.RequestResponse, err error) {
	if req == nil || req.RequestId == "" || req.Reason == "" {
		return nil, ErrInvalidRequest
	}
	actor, err := currentActor(l.svcCtx, r)
	if err != nil {
		return nil, err
	}
	registry, users, requestRepo, audit, err := requestRepositories(l.svcCtx)
	if err != nil {
		return nil, err
	}
	secretViews := l.svcCtx.Repositories.SecretViews()
	return transitionRequest(l.ctx, r, actor.UserID, actor.Email, actor.Role, registry, users, requestRepo, audit, transitionInput{
		requestID:       req.RequestId,
		reason:          req.Reason,
		event:           requeststate.EventApprove,
		stepName:        "request.approved",
		decision:        "approved",
		requireApprover: true,
		secretViews:     secretViews,
	})

}
