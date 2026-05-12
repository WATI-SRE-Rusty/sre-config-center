// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.1

package secretviews

import (
	"errors"
	"net/http"

	"github.com/wati/config-center/apps/api/internal/logic/secretviews"
	"github.com/wati/config-center/apps/api/internal/svc"
	"github.com/wati/config-center/apps/api/internal/types"
	"github.com/zeromicro/go-zero/rest/httpx"
)

func ConsumeSecretViewHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.SecretViewConsumeRequest
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		l := secretviews.NewConsumeSecretViewLogic(r.Context(), svcCtx)
		resp, err := l.ConsumeSecretView(r, &req)
		if err != nil {
			writeSecretViewError(r, w, err)
		} else {
			w.Header().Set("Cache-Control", "no-store")
			w.Header().Set("Pragma", "no-cache")
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}

func writeSecretViewError(r *http.Request, w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, secretviews.ErrInvalidRequest):
		httpx.WriteJsonCtx(r.Context(), w, http.StatusBadRequest, types.ErrorResponse{Error: types.ErrorBody{Code: "invalid_request", Message: "invalid request"}})
	case errors.Is(err, secretviews.ErrUnauthenticated):
		httpx.WriteJsonCtx(r.Context(), w, http.StatusUnauthorized, types.ErrorResponse{Error: types.ErrorBody{Code: "unauthenticated", Message: "authentication required"}})
	case errors.Is(err, secretviews.ErrPermissionDenied):
		httpx.WriteJsonCtx(r.Context(), w, http.StatusForbidden, types.ErrorResponse{Error: types.ErrorBody{Code: "permission_denied", Message: "permission denied"}})
	case errors.Is(err, secretviews.ErrNotFound):
		httpx.WriteJsonCtx(r.Context(), w, http.StatusNotFound, types.ErrorResponse{Error: types.ErrorBody{Code: "not_found", Message: "not found"}})
	case errors.Is(err, secretviews.ErrSecretViewExpired):
		httpx.WriteJsonCtx(r.Context(), w, http.StatusGone, types.ErrorResponse{Error: types.ErrorBody{Code: "secret_view_expired", Message: "secret view expired"}})
	case errors.Is(err, secretviews.ErrSecretViewConsumed):
		httpx.WriteJsonCtx(r.Context(), w, http.StatusConflict, types.ErrorResponse{Error: types.ErrorBody{Code: "secret_view_consumed", Message: "secret view already consumed"}})
	case errors.Is(err, secretviews.ErrSourceUnavailable):
		httpx.WriteJsonCtx(r.Context(), w, http.StatusServiceUnavailable, types.ErrorResponse{Error: types.ErrorBody{Code: "source_unavailable", Message: "source unavailable"}})
	case errors.Is(err, secretviews.ErrAuthRuntimeUnavailable), errors.Is(err, secretviews.ErrRepositoryUnavailable):
		httpx.WriteJsonCtx(r.Context(), w, http.StatusServiceUnavailable, types.ErrorResponse{Error: types.ErrorBody{Code: "service_unavailable", Message: "service unavailable"}})
	default:
		httpx.ErrorCtx(r.Context(), w, err)
	}
}
