// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.1

package restore

import (
	"errors"
	"net/http"

	"github.com/wati/config-center/apps/api/internal/logic/restore"
	"github.com/wati/config-center/apps/api/internal/svc"
	"github.com/wati/config-center/apps/api/internal/types"
	"github.com/zeromicro/go-zero/rest/httpx"
)

func PreviewRestoreHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.RestorePreviewRequest
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		l := restore.NewPreviewRestoreLogic(r.Context(), svcCtx)
		resp, err := l.PreviewRestore(r, &req)
		if err != nil {
			writeRestoreError(r, w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}

func writeRestoreError(r *http.Request, w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, restore.ErrInvalidRequest):
		httpx.WriteJsonCtx(r.Context(), w, http.StatusBadRequest, types.ErrorResponse{Error: types.ErrorBody{Code: "invalid_request", Message: "invalid request"}})
	case errors.Is(err, restore.ErrUnauthenticated):
		httpx.WriteJsonCtx(r.Context(), w, http.StatusUnauthorized, types.ErrorResponse{Error: types.ErrorBody{Code: "unauthenticated", Message: "authentication required"}})
	case errors.Is(err, restore.ErrPermissionDenied):
		httpx.WriteJsonCtx(r.Context(), w, http.StatusForbidden, types.ErrorResponse{Error: types.ErrorBody{Code: "permission_denied", Message: "permission denied"}})
	case errors.Is(err, restore.ErrNotFound):
		httpx.WriteJsonCtx(r.Context(), w, http.StatusNotFound, types.ErrorResponse{Error: types.ErrorBody{Code: "not_found", Message: "not found"}})
	case errors.Is(err, restore.ErrAuthRuntimeUnavailable), errors.Is(err, restore.ErrRepositoryUnavailable):
		httpx.WriteJsonCtx(r.Context(), w, http.StatusServiceUnavailable, types.ErrorResponse{Error: types.ErrorBody{Code: "service_unavailable", Message: "service unavailable"}})
	default:
		httpx.ErrorCtx(r.Context(), w, err)
	}
}
