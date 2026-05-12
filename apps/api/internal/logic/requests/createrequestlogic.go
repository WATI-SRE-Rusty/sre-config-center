// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.1

package requests

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	policydomain "github.com/wati/config-center/apps/api/internal/domain/policy"
	"github.com/wati/config-center/apps/api/internal/domain/requeststate"
	"github.com/wati/config-center/apps/api/internal/repository/db"
	"github.com/wati/config-center/apps/api/internal/svc"
	"github.com/wati/config-center/apps/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type CreateRequestLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewCreateRequestLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CreateRequestLogic {
	return &CreateRequestLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *CreateRequestLogic) CreateRequest(r *http.Request, req *types.CreateRequestBody) (resp *types.RequestResponse, err error) {
	actor, err := currentActor(l.svcCtx, r)
	if err != nil {
		return nil, err
	}
	if req == nil || strings.TrimSpace(req.Type) == "" || strings.TrimSpace(req.Service) == "" || strings.TrimSpace(req.Environment) == "" || strings.TrimSpace(req.SourceId) == "" || strings.TrimSpace(req.Reason) == "" {
		return nil, ErrInvalidRequest
	}
	registry, users, requestRepo, audit, err := requestRepositories(l.svcCtx)
	if err != nil {
		return nil, err
	}
	service, environment, err := resolveScope(l.ctx, registry, req.Service, req.Environment)
	if err != nil {
		return nil, err
	}
	source, err := registry.GetActiveSourceByID(l.ctx, req.SourceId)
	if err != nil {
		return nil, mapRegistryError(err)
	}
	if source.ServiceID != service.ID || source.EnvironmentID != environment.ID {
		return nil, ErrNotFound
	}
	if strings.TrimSpace(req.IdempotencyKey) != "" {
		existing, err := requestRepo.GetRequestByIdempotencyKey(l.ctx, db.GetRequestByIdempotencyKeyParams{
			RequesterID:    actor.UserID,
			ServiceID:      service.ID,
			EnvironmentID:  environment.ID,
			Type:           req.Type,
			IdempotencyKey: nullableText(req.IdempotencyKey),
		})
		if err == nil {
			return &types.RequestResponse{Request: mapRequest(existing)}, nil
		}
		if !errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrRepositoryUnavailable
		}
	}
	if req.FragmentId != "" {
		fragment, err := registry.GetFragmentByID(l.ctx, req.FragmentId)
		if err != nil {
			return nil, mapRegistryError(err)
		}
		if fragment.SourceID != source.ID {
			return nil, ErrNotFound
		}
	}
	assignments, err := users.ListActiveRoleAssignmentsForUser(l.ctx, actor.UserID)
	if err != nil {
		return nil, ErrRepositoryUnavailable
	}
	selectedRole, hasAccess := selectedScopedRole(actor, assignments, service, environment)
	action, err := policyActionForRequestType(req.Type)
	if err != nil {
		return nil, err
	}
	output := evaluatePolicy(selectedRole, action, environment, hasAccess, req.Type)
	if output.Decision == policydomain.DecisionDenied {
		return nil, ErrPermissionDenied
	}
	payload, err := jsonBytesOrDefault(req.RedactedPayload)
	if err != nil {
		return nil, err
	}
	diff, err := jsonBytesOrDefault(req.RedactedDiff)
	if err != nil {
		return nil, err
	}
	ts := now()
	created, err := requestRepo.CreateRequest(l.ctx, db.CreateRequestParams{
		ID:                     newID("req"),
		RequestNo:              newRequestNo(ts),
		Type:                   req.Type,
		Status:                 string(requeststate.StateDraft),
		ServiceID:              service.ID,
		EnvironmentID:          environment.ID,
		SourceID:               source.ID,
		FragmentID:             nullableText(req.FragmentId),
		RequesterID:            actor.UserID,
		RequesterRole:          string(selectedRole),
		RequiredApproverRole:   nullableText(output.RequiredApproverRole),
		ApprovalRule:           nullableText(output.ApprovalRule),
		IdempotencyKey:         nullableText(req.IdempotencyKey),
		ExpectedNativeRevision: nullableText(req.ExpectedNativeRevision),
		RedactedPayload:        payload,
		RedactedDiff:           diff,
		CreatedAt:              nullableTimestamptz(ts),
		ExpiresAt:              nullableTimestamptz(ts.Add(7 * 24 * time.Hour)),
	})
	if err != nil {
		return nil, ErrRepositoryUnavailable
	}
	if err := createStep(l.ctx, requestRepo, created.ID, "request.created"); err != nil {
		return nil, err
	}
	if err := createAudit(l.ctx, r, audit, actor.UserID, actor.Email, string(selectedRole), "request.created", map[string]any{
		"request_id": created.ID,
		"type":       created.Type,
	}); err != nil {
		return nil, ErrRepositoryUnavailable
	}

	return &types.RequestResponse{Request: mapRequest(created)}, nil
}
