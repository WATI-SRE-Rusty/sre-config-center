// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.1

package requests

import (
	"context"
	"net/http"

	policydomain "github.com/wati/config-center/apps/api/internal/domain/policy"
	"github.com/wati/config-center/apps/api/internal/domain/requeststate"
	"github.com/wati/config-center/apps/api/internal/svc"
	"github.com/wati/config-center/apps/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type SubmitRequestLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewSubmitRequestLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SubmitRequestLogic {
	return &SubmitRequestLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *SubmitRequestLogic) SubmitRequest(r *http.Request, req *types.RequestPath) (resp *types.RequestResponse, err error) {
	if req == nil || req.RequestId == "" {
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
	request, err := requestRepo.GetRequestByID(l.ctx, req.RequestId)
	if err != nil {
		return nil, mapRegistryError(err)
	}
	service, environment, err := resolveScopeByID(l.ctx, registry, request.ServiceID, request.EnvironmentID)
	if err != nil {
		return nil, err
	}
	assignments, err := users.ListActiveRoleAssignmentsForUser(l.ctx, actor.UserID)
	if err != nil {
		return nil, ErrRepositoryUnavailable
	}
	secretViews := l.svcCtx.Repositories.SecretViews()
	selectedRole, hasAccess := selectedScopedRole(actor, assignments, service, environment)
	action, err := policyActionForRequestType(request.Type)
	if err != nil {
		return nil, err
	}
	output := evaluatePolicy(selectedRole, action, environment, hasAccess, request.Type)
	switch output.Decision {
	case policydomain.DecisionAllowed:
		return transitionRequest(l.ctx, r, actor.UserID, actor.Email, string(selectedRole), registry, users, requestRepo, audit, transitionInput{
			requestID:      req.RequestId,
			event:          requeststate.EventDirectApprove,
			stepName:       "request.submitted",
			extraStepNames: []string{"request.approved"},
			decision:       "approved",
			reason:         "direct approval",
			secretViews:    secretViews,
		})
	case policydomain.DecisionRequestRequired:
		return transitionRequest(l.ctx, r, actor.UserID, actor.Email, string(selectedRole), registry, users, requestRepo, audit, transitionInput{
			requestID: req.RequestId,
			event:     requeststate.EventSubmitForApproval,
			stepName:  "request.submitted",
		})
	default:
		return nil, ErrPermissionDenied
	}

}
