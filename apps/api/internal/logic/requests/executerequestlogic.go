// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.1

package requests

import (
	"context"
	"net/http"

	"github.com/wati/config-center/apps/api/internal/adapter"
	policydomain "github.com/wati/config-center/apps/api/internal/domain/policy"
	"github.com/wati/config-center/apps/api/internal/domain/requeststate"
	"github.com/wati/config-center/apps/api/internal/repository/db"
	"github.com/wati/config-center/apps/api/internal/svc"
	"github.com/wati/config-center/apps/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type ExecuteRequestLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewExecuteRequestLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ExecuteRequestLogic {
	return &ExecuteRequestLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *ExecuteRequestLogic) ExecuteRequest(r *http.Request, req *types.RequestPath) (resp *types.RequestResponse, err error) {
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
	versionRepo := l.svcCtx.Repositories.Versions()
	if versionRepo == nil {
		return nil, ErrRepositoryUnavailable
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
	selectedRole, hasAccess := selectedScopedRole(actor, assignments, service, environment)
	output := evaluatePolicy(selectedRole, policydomain.ActionDirectApply, environment, hasAccess, request.Type)
	if output.Decision != policydomain.DecisionAllowed {
		return nil, ErrPermissionDenied
	}
	count, err := requestRepo.CountExecutingRequestsByScope(l.ctx, db.CountExecutingRequestsByScopeParams{
		ServiceID:     request.ServiceID,
		EnvironmentID: request.EnvironmentID,
		ID:            request.ID,
	})
	if err != nil {
		return nil, ErrRepositoryUnavailable
	}
	if count > 0 {
		return nil, ErrScopeLocked
	}
	source, err := registry.GetActiveSourceByID(l.ctx, request.SourceID)
	if err != nil {
		return nil, mapRegistryError(err)
	}
	if source.ServiceID != request.ServiceID || source.EnvironmentID != request.EnvironmentID {
		return nil, ErrNotFound
	}
	fragment := db.Fragment{}
	if request.FragmentID.Valid {
		fragment, err = registry.GetFragmentByID(l.ctx, request.FragmentID.String)
		if err != nil {
			return nil, mapRegistryError(err)
		}
		if fragment.SourceID != source.ID {
			return nil, ErrNotFound
		}
	}
	if l.svcCtx == nil || l.svcCtx.SourceReaders == nil {
		return nil, ErrSourceUnavailable
	}
	executing, err := transitionExecutionStatus(l.ctx, requestRepo, request, requeststate.EventStartExecution)
	if err != nil {
		return nil, err
	}
	sourceRef, fragmentRef, err := adapterRefs(source, fragment)
	if err != nil {
		return nil, ErrSourceUnavailable
	}
	current, err := l.svcCtx.SourceReaders.Read(l.ctx, sourceRef, fragmentRef)
	if err != nil {
		return nil, ErrSourceUnavailable
	}
	if request.ExpectedNativeRevision.Valid && request.ExpectedNativeRevision.String != current.NativeRevision {
		conflicted, err := transitionExecutionStatus(l.ctx, requestRepo, executing, requeststate.EventConflict)
		if err != nil {
			return nil, err
		}
		_ = createStep(l.ctx, requestRepo, request.ID, "request.conflicted")
		return &types.RequestResponse{Request: mapRequest(conflicted)}, nil
	}
	draft := adapter.Draft{
		ExpectedNativeRevision: textValue(request.ExpectedNativeRevision),
		Format:                 fragment.FragmentType,
		Content:                string(request.RedactedPayload),
	}
	if err := l.svcCtx.SourceReaders.Validate(l.ctx, sourceRef, fragmentRef, draft); err != nil {
		failed, _ := transitionExecutionStatus(l.ctx, requestRepo, executing, requeststate.EventFail)
		_ = createStep(l.ctx, requestRepo, request.ID, "request.failed")
		return &types.RequestResponse{Request: mapRequest(failed)}, nil
	}
	snapshotURI, err := l.svcCtx.SourceReaders.Backup(l.ctx, sourceRef)
	if err != nil {
		failed, _ := transitionExecutionStatus(l.ctx, requestRepo, executing, requeststate.EventFail)
		_ = createStep(l.ctx, requestRepo, request.ID, "request.failed")
		return &types.RequestResponse{Request: mapRequest(failed)}, nil
	}
	newNativeRevision, err := l.svcCtx.SourceReaders.Apply(l.ctx, sourceRef, fragmentRef, draft)
	if err != nil {
		failed, _ := transitionExecutionStatus(l.ctx, requestRepo, executing, requeststate.EventFail)
		_ = createStep(l.ctx, requestRepo, request.ID, "request.failed")
		return &types.RequestResponse{Request: mapRequest(failed)}, nil
	}
	if err := finalizeSourceVersion(l.ctx, versionRepo, request, source, snapshotURI, newNativeRevision); err != nil {
		finalizeFailed, transitionErr := transitionExecutionStatus(l.ctx, requestRepo, executing, requeststate.EventFinalizeFail)
		if transitionErr != nil {
			return nil, transitionErr
		}
		return &types.RequestResponse{Request: mapRequest(finalizeFailed)}, nil
	}
	if err := createStep(l.ctx, requestRepo, request.ID, "request.applied"); err != nil {
		finalizeFailed, transitionErr := transitionExecutionStatus(l.ctx, requestRepo, executing, requeststate.EventFinalizeFail)
		if transitionErr != nil {
			return nil, transitionErr
		}
		return &types.RequestResponse{Request: mapRequest(finalizeFailed)}, nil
	}
	completed, err := transitionExecutionStatus(l.ctx, requestRepo, executing, requeststate.EventComplete)
	if err != nil {
		return nil, err
	}
	if err := createStep(l.ctx, requestRepo, request.ID, "request.completed"); err != nil {
		return nil, err
	}
	if err := createAudit(l.ctx, r, audit, actor.UserID, actor.Email, string(selectedRole), "request.executed", map[string]any{
		"request_id": request.ID,
		"status":     completed.Status,
	}); err != nil {
		return nil, ErrRepositoryUnavailable
	}

	return &types.RequestResponse{Request: mapRequest(completed)}, nil
}
