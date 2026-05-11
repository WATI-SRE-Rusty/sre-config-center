// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.1

package policy

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/wati/config-center/apps/api/internal/authruntime"
	policydomain "github.com/wati/config-center/apps/api/internal/domain/policy"
	"github.com/wati/config-center/apps/api/internal/repository"
	"github.com/wati/config-center/apps/api/internal/repository/db"
	"github.com/wati/config-center/apps/api/internal/svc"
	"github.com/wati/config-center/apps/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

var (
	ErrUnauthenticated        = errors.New("unauthenticated")
	ErrInvalidRequest         = errors.New("invalid request")
	ErrNotFound               = errors.New("not found")
	ErrAuthRuntimeUnavailable = errors.New("auth runtime is unavailable")
	ErrRepositoryUnavailable  = errors.New("repository is unavailable")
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

func (l *EvaluatePolicyLogic) EvaluatePolicy(r *http.Request, req *types.PolicyEvaluateRequest) (resp *types.PolicyEvaluateResponse, err error) {
	if req == nil || req.Action == "" || req.Service == "" || req.Environment == "" {
		return nil, ErrInvalidRequest
	}

	actor, err := currentActor(l.svcCtx, r)
	if err != nil {
		return nil, err
	}

	registry, users, err := policyRepositories(l.svcCtx)
	if err != nil {
		return nil, err
	}

	service, err := registry.GetActiveServiceByName(l.ctx, req.Service)
	if err != nil {
		return nil, mapRegistryError(err)
	}

	environment, err := registry.GetActiveEnvironmentByName(l.ctx, db.GetActiveEnvironmentByNameParams{
		ServiceID: service.ID,
		Name:      req.Environment,
	})
	if err != nil {
		return nil, mapRegistryError(err)
	}

	assignments, err := users.ListActiveRoleAssignmentsForUser(l.ctx, actor.UserID)
	if err != nil {
		return nil, ErrRepositoryUnavailable
	}

	action, err := toDomainAction(req.Action)
	if err != nil {
		return nil, err
	}

	selectedRole, hasScopeAccess := selectedScopedRole(actor, assignments, service, environment)
	output := policydomain.Evaluate(policydomain.Input{
		ActorRole:       selectedRole,
		Action:          action,
		Stage:           policydomain.Stage(environment.Stage),
		IsQAEnvironment: environment.IsQaEnvironment,
		HasScopeAccess:  hasScopeAccess,
		RequestType:     toDomainRequestType(req.RequestType),
	})

	return &types.PolicyEvaluateResponse{
		Decision:             string(output.Decision),
		ActorRole:            string(output.ActorRole),
		RequiredApproverRole: output.RequiredApproverRole,
		ApprovalRule:         output.ApprovalRule,
		Reason:               output.Reason,
	}, nil
}

func currentActor(svcCtx *svc.ServiceContext, req *http.Request) (authruntime.Actor, error) {
	if svcCtx == nil || svcCtx.Auth == nil {
		return authruntime.Actor{}, ErrAuthRuntimeUnavailable
	}
	actor, err := svcCtx.Auth.CurrentActor(req)
	if err != nil {
		return authruntime.Actor{}, mapSessionError(err)
	}
	return actor, nil
}

func mapSessionError(err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, authruntime.ErrUserSuspended) {
		return err
	}
	if errors.Is(err, pgx.ErrNoRows) || strings.Contains(err.Error(), "session cookie is required") {
		return ErrUnauthenticated
	}
	return err
}

func policyRepositories(svcCtx *svc.ServiceContext) (repository.RegistryRepository, repository.UserRepository, error) {
	if svcCtx == nil || svcCtx.Repositories == nil {
		return nil, nil, ErrRepositoryUnavailable
	}
	registry := svcCtx.Repositories.Registry()
	users := svcCtx.Repositories.Users()
	if registry == nil || users == nil {
		return nil, nil, ErrRepositoryUnavailable
	}
	return registry, users, nil
}

func mapRegistryError(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	return ErrRepositoryUnavailable
}

func selectedScopedRole(actor authruntime.Actor, assignments []db.RoleAssignment, service db.Service, environment db.Environment) (policydomain.Role, bool) {
	type match struct {
		role        policydomain.Role
		specificity int
	}

	best := match{}
	for _, assignment := range assignments {
		specificity, ok := assignmentSpecificity(assignment, service, environment)
		if !ok || specificity <= best.specificity {
			continue
		}
		best = match{role: policydomain.Role(assignment.Role), specificity: specificity}
	}
	if best.specificity > 0 {
		return best.role, true
	}
	if len(assignments) == 0 && actor.Role != "" {
		return policydomain.Role(actor.Role), true
	}
	if actor.Role != "" {
		return policydomain.Role(actor.Role), false
	}
	return policydomain.RoleDev, false
}

func assignmentSpecificity(assignment db.RoleAssignment, service db.Service, environment db.Environment) (int, bool) {
	switch assignment.ScopeType {
	case "global":
		return 1, true
	case "service":
		return 2, assignment.ServiceName.Valid && assignment.ServiceName.String == service.Name
	case "service_environment":
		return 3, assignment.ServiceName.Valid && assignment.ServiceName.String == service.Name &&
			assignment.EnvironmentName.Valid && assignment.EnvironmentName.String == environment.Name
	default:
		return 0, false
	}
}

func toDomainAction(action string) (policydomain.Action, error) {
	switch action {
	case "read_plain":
		return policydomain.ActionReadPlain, nil
	case "submit_change_request", "edit_fragment":
		return policydomain.ActionEditFragment, nil
	case "direct_apply":
		return policydomain.ActionDirectApply, nil
	case "approve_request":
		return policydomain.ActionApproveRequest, nil
	case "view_secret", "request_view_secret":
		return policydomain.ActionRequestSecret, nil
	case "direct_view_secret":
		return policydomain.ActionDirectSecret, nil
	case "rotate_secret":
		return policydomain.ActionRotateSecret, nil
	case "restore":
		return policydomain.ActionRestore, nil
	case "manage_users":
		return policydomain.ActionManageUsers, nil
	default:
		return "", ErrInvalidRequest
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
