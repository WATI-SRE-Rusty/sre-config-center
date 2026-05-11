// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.1

package policy

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/wati/config-center/apps/api/internal/authruntime"
	logicpolicy "github.com/wati/config-center/apps/api/internal/logic/policy"
	"github.com/wati/config-center/apps/api/internal/svc"
	"github.com/wati/config-center/apps/api/internal/types"
	"github.com/zeromicro/go-zero/rest/httpx"
)

func EvaluatePolicyHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.PolicyEvaluateRequest
		if err := httpx.Parse(r, &req); err != nil {
			writePolicyJSONError(w, http.StatusBadRequest, "invalid_request", "invalid request")
			return
		}

		l := logicpolicy.NewEvaluatePolicyLogic(r.Context(), svcCtx)
		resp, err := l.EvaluatePolicy(r, &req)
		if err != nil {
			if writePolicyError(w, err) {
				return
			}
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}

type policyErrorResponse struct {
	Error policyErrorBody `json:"error"`
}

type policyErrorBody struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func writePolicyError(w http.ResponseWriter, err error) bool {
	switch {
	case errors.Is(err, logicpolicy.ErrUnauthenticated):
		writePolicyJSONError(w, http.StatusUnauthorized, "unauthenticated", "authentication required")
		return true
	case errors.Is(err, authruntime.ErrUserSuspended):
		writePolicyJSONError(w, http.StatusForbidden, "user_suspended", "user is suspended")
		return true
	case errors.Is(err, logicpolicy.ErrNotFound):
		writePolicyJSONError(w, http.StatusNotFound, "not_found", "not found")
		return true
	case errors.Is(err, logicpolicy.ErrInvalidRequest):
		writePolicyJSONError(w, http.StatusBadRequest, "invalid_request", "invalid request")
		return true
	case errors.Is(err, logicpolicy.ErrAuthRuntimeUnavailable), errors.Is(err, logicpolicy.ErrRepositoryUnavailable):
		writePolicyJSONError(w, http.StatusServiceUnavailable, "service_unavailable", "service unavailable")
		return true
	default:
		return false
	}
}

func writePolicyJSONError(w http.ResponseWriter, status int, code string, message string) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(policyErrorResponse{
		Error: policyErrorBody{
			Code:    code,
			Message: message,
		},
	})
}
