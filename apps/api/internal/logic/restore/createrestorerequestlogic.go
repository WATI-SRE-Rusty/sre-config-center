// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.1

package restore

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	policydomain "github.com/wati/config-center/apps/api/internal/domain/policy"
	"github.com/wati/config-center/apps/api/internal/domain/requeststate"
	"github.com/wati/config-center/apps/api/internal/observability"
	"github.com/wati/config-center/apps/api/internal/repository"
	"github.com/wati/config-center/apps/api/internal/repository/db"
	"github.com/wati/config-center/apps/api/internal/svc"
	"github.com/wati/config-center/apps/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type CreateRestoreRequestLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewCreateRestoreRequestLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CreateRestoreRequestLogic {
	return &CreateRestoreRequestLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *CreateRestoreRequestLogic) CreateRestoreRequest(r *http.Request, req *types.RestoreRequestBody) (resp *types.RequestResponse, err error) {
	if req == nil || strings.TrimSpace(req.Service) == "" || strings.TrimSpace(req.Environment) == "" || strings.TrimSpace(req.SourceId) == "" || strings.TrimSpace(req.FromVersionId) == "" || strings.TrimSpace(req.TargetVersionId) == "" || strings.TrimSpace(req.Reason) == "" {
		return nil, ErrInvalidRequest
	}
	actor, err := currentActor(l.svcCtx, r)
	if err != nil {
		return nil, err
	}
	registry, users, requestRepo, _, versions, restoreJobs, err := repositories(l.svcCtx)
	if err != nil {
		return nil, err
	}
	service, environment, err := resolveScope(l.ctx, registry, req.Service, req.Environment)
	if err != nil {
		return nil, err
	}
	source, err := registry.GetActiveSourceByID(l.ctx, req.SourceId)
	if err != nil {
		return nil, mapRepositoryError(err)
	}
	if source.ServiceID != service.ID || source.EnvironmentID != environment.ID {
		return nil, ErrNotFound
	}
	assignments, err := users.ListActiveRoleAssignmentsForUser(l.ctx, actor.UserID)
	if err != nil {
		return nil, ErrRepositoryUnavailable
	}
	selectedRole, hasAccess := selectedScopedRole(actor, assignments, service, environment)
	output := evaluatePolicy(selectedRole, environment, hasAccess)
	if output.Decision == policydomain.DecisionDenied {
		return nil, ErrPermissionDenied
	}
	if strings.TrimSpace(req.IdempotencyKey) != "" {
		existing, err := requestRepo.GetRequestByIdempotencyKey(l.ctx, db.GetRequestByIdempotencyKeyParams{
			RequesterID:    actor.UserID,
			ServiceID:      service.ID,
			EnvironmentID:  environment.ID,
			Type:           "restore",
			IdempotencyKey: nullableText(req.IdempotencyKey),
		})
		if err == nil {
			if _, err := restoreJobs.GetRestoreJobByRequestID(l.ctx, existing.ID); err != nil {
				return nil, ErrRepositoryUnavailable
			}
			return &types.RequestResponse{Request: mapRequest(existing)}, nil
		}
		if !errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrRepositoryUnavailable
		}
	}
	from, err := versions.GetSourceVersionByID(l.ctx, req.FromVersionId)
	if err != nil {
		return nil, mapRepositoryError(err)
	}
	target, err := versions.GetSourceVersionByID(l.ctx, req.TargetVersionId)
	if err != nil {
		return nil, mapRepositoryError(err)
	}
	if from.SourceID != req.SourceId || target.SourceID != req.SourceId {
		return nil, ErrInvalidRequest
	}
	metadata, err := restoreMetadata(req)
	if err != nil {
		return nil, ErrInvalidRequest
	}
	ts := now()
	requestID := newID("req")
	requestParams := db.CreateRequestParams{
		ID:                   requestID,
		RequestNo:            newRequestNo(ts),
		Type:                 "restore",
		Status:               string(requeststate.StateDraft),
		ServiceID:            service.ID,
		EnvironmentID:        environment.ID,
		SourceID:             source.ID,
		RequesterID:          actor.UserID,
		RequesterRole:        string(selectedRole),
		RequiredApproverRole: nullableText(output.RequiredApproverRole),
		ApprovalRule:         nullableText(output.ApprovalRule),
		IdempotencyKey:       nullableText(req.IdempotencyKey),
		RedactedPayload:      metadata,
		RedactedDiff:         metadata,
		CreatedAt:            nullableTimestamptz(ts),
		ExpiresAt:            nullableTimestamptz(ts.Add(7 * 24 * time.Hour)),
	}
	stepParams := db.CreateRequestStepParams{
		ID:        newID("step"),
		RequestID: requestID,
		StepName:  "request.created",
		Status:    "succeeded",
		Metadata:  []byte(`{}`),
	}
	auditParams, err := restoreAuditParams(r, actor.UserID, actor.Email, string(selectedRole), "request.created", map[string]any{
		"request_id": requestID,
		"type":       "restore",
	})
	if err != nil {
		return nil, ErrRepositoryUnavailable
	}
	restoreJobParams := db.CreateRestoreJobParams{
		ID:              "restore_job_" + requestID,
		RequestID:       requestID,
		SourceID:        req.SourceId,
		FromVersionID:   req.FromVersionId,
		TargetVersionID: nullableText(req.TargetVersionId),
		Status:          string(requeststate.StateDraft),
		CreatedAt:       nullableTimestamptz(ts),
	}
	created, _, err := restoreJobs.CreateRestoreRequestWithJob(l.ctx, repository.CreateRestoreRequestWithJobParams{
		Request:    requestParams,
		Step:       stepParams,
		AuditEvent: auditParams,
		RestoreJob: restoreJobParams,
	})
	if err != nil {
		return nil, ErrRepositoryUnavailable
	}
	return &types.RequestResponse{Request: mapRequest(created)}, nil
}

func mapRequest(request db.Request) types.RequestInfo {
	return types.RequestInfo{
		Id:                   request.ID,
		RequestNo:            request.RequestNo,
		Type:                 request.Type,
		Status:               request.Status,
		RequesterRole:        request.RequesterRole,
		RequiredApproverRole: textValue(request.RequiredApproverRole),
		ApprovalRule:         textValue(request.ApprovalRule),
	}
}

func restoreAuditParams(req *http.Request, actorID string, actorEmail string, actorRole string, action string, metadata map[string]any) (db.CreateAuditEventParams, error) {
	body, err := json.Marshal(observability.RedactMap(metadata))
	if err != nil {
		return db.CreateAuditEventParams{}, err
	}
	return db.CreateAuditEventParams{
		ID:               newID("audit"),
		ActorUserID:      nullableText(actorID),
		ActorEmail:       actorEmail,
		ActorRole:        nullableText(actorRole),
		Action:           action,
		Result:           "succeeded",
		ClientIp:         nullableText(clientIP(req)),
		UserAgent:        nullableText(userAgent(req)),
		RedactedMetadata: body,
		CreatedAt:        nullableTimestamptz(now()),
	}, nil
}

func userAgent(req *http.Request) string {
	if req == nil {
		return ""
	}
	return req.UserAgent()
}

func clientIP(req *http.Request) string {
	if req == nil {
		return ""
	}
	return strings.TrimSpace(req.RemoteAddr)
}
