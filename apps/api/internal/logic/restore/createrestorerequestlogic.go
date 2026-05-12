// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.1

package restore

import (
	"context"
	"net/http"
	"strings"

	requestlogic "github.com/wati/config-center/apps/api/internal/logic/requests"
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
	if req == nil || strings.TrimSpace(req.SourceId) == "" || strings.TrimSpace(req.FromVersionId) == "" || strings.TrimSpace(req.TargetVersionId) == "" || strings.TrimSpace(req.Reason) == "" {
		return nil, ErrInvalidRequest
	}
	_, _, versions, restoreJobs, err := repositories(l.svcCtx)
	if err != nil {
		return nil, err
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
	create := requestlogic.NewCreateRequestLogic(l.ctx, l.svcCtx)
	resp, err = create.CreateRequest(r, &types.CreateRequestBody{
		Type:            "restore",
		Service:         req.Service,
		Environment:     req.Environment,
		SourceId:        req.SourceId,
		Reason:          req.Reason,
		IdempotencyKey:  req.IdempotencyKey,
		RedactedPayload: string(metadata),
		RedactedDiff:    string(metadata),
	})
	if err != nil {
		return nil, err
	}
	if _, err := restoreJobs.CreateRestoreJob(l.ctx, db.CreateRestoreJobParams{
		ID:              "restore_job_" + resp.Request.Id,
		RequestID:       resp.Request.Id,
		SourceID:        req.SourceId,
		FromVersionID:   req.FromVersionId,
		TargetVersionID: nullableText(req.TargetVersionId),
		Status:          resp.Request.Status,
		CreatedAt:       nullableTimestamptz(now()),
	}); err != nil {
		return nil, ErrRepositoryUnavailable
	}
	return resp, nil
}
