// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.1

package restore

import (
	"context"
	"net/http"
	"strings"

	"github.com/wati/config-center/apps/api/internal/svc"
	"github.com/wati/config-center/apps/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type PreviewRestoreLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewPreviewRestoreLogic(ctx context.Context, svcCtx *svc.ServiceContext) *PreviewRestoreLogic {
	return &PreviewRestoreLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *PreviewRestoreLogic) PreviewRestore(r *http.Request, req *types.RestorePreviewRequest) (resp *types.RestorePreviewResponse, err error) {
	if req == nil || strings.TrimSpace(req.SourceId) == "" || strings.TrimSpace(req.FromVersionId) == "" || strings.TrimSpace(req.TargetVersionId) == "" {
		return nil, ErrInvalidRequest
	}
	actor, err := currentActor(l.svcCtx, r)
	if err != nil {
		return nil, err
	}
	registry, users, _, _, versions, _, err := repositories(l.svcCtx)
	if err != nil {
		return nil, err
	}
	source, err := registry.GetActiveSourceByID(l.ctx, req.SourceId)
	if err != nil {
		return nil, mapRepositoryError(err)
	}
	if err := requireSourceAccess(l.ctx, registry, users, actor, source); err != nil {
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
	if from.SourceID != source.ID || target.SourceID != source.ID {
		return nil, ErrInvalidRequest
	}
	return &types.RestorePreviewResponse{
		SourceId:        source.ID,
		FromVersion:     mapVersion(from),
		TargetVersion:   mapVersion(target),
		Impact:          "restore_will_create_new_current_version",
		RedactedSummary: string(target.RedactedSummary),
	}, nil
}
