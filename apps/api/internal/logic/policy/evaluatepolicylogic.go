// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.1

package policy

import (
	"context"
	"strings"

	policydomain "github.com/wati/config-center/apps/api/internal/domain/policy"
	"github.com/wati/config-center/apps/api/internal/svc"
	"github.com/wati/config-center/apps/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type EvaluatePolicyLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewEvaluatePolicyLogic(ctx context.Context, svcCtx *svc.ServiceContext) *EvaluatePolicyLogic {
	return &EvaluatePolicyLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *EvaluatePolicyLogic) EvaluatePolicy(req *types.PolicyEvaluateRequest) (resp *types.PolicyEvaluateResponse, err error) {
	output := policydomain.Evaluate(policydomain.Input{
		ActorRole:       policydomain.RoleDev,
		Action:          toDomainAction(req.Action),
		Stage:           toDomainStage(req.Environment),
		IsQAEnvironment: isQAEnvironment(req.Environment),
		HasScopeAccess:  true,
		RequestType:      toDomainRequestType(req.RequestType),
	})

	return &types.PolicyEvaluateResponse{
		Decision:             string(output.Decision),
		ActorRole:            string(output.ActorRole),
		RequiredApproverRole: output.RequiredApproverRole,
		ApprovalRule:         output.ApprovalRule,
		Reason:               output.Reason,
	}, nil
}

func toDomainAction(action string) policydomain.Action {
	switch action {
	case "read_plain":
		return policydomain.ActionReadPlain
	case "direct_apply":
		return policydomain.ActionDirectApply
	case "approve_request":
		return policydomain.ActionApproveRequest
	case "request_view_secret":
		return policydomain.ActionRequestSecret
	case "direct_view_secret":
		return policydomain.ActionDirectSecret
	case "rotate_secret":
		return policydomain.ActionRotateSecret
	case "restore":
		return policydomain.ActionRestore
	case "manage_users":
		return policydomain.ActionManageUsers
	default:
		return policydomain.ActionEditFragment
	}
}

func toDomainStage(environment string) policydomain.Stage {
	normalized := strings.ToLower(environment)
	switch {
	case strings.Contains(normalized, "prod"):
		return policydomain.StageProd
	case strings.Contains(normalized, "stage"), strings.Contains(normalized, "st-"):
		return policydomain.StageStage
	default:
		return policydomain.StageDev
	}
}

func isQAEnvironment(environment string) bool {
	return strings.Contains(strings.ToLower(environment), "qa")
}

func toDomainRequestType(requestType string) policydomain.RequestType {
	switch requestType {
	case "view_secret":
		return policydomain.RequestTypeViewSecret
	case "rotate_secret":
		return policydomain.RequestTypeRotateSecret
	case "restore":
		return policydomain.RequestTypeRestore
	default:
		return policydomain.RequestTypeChangeConfig
	}
}
