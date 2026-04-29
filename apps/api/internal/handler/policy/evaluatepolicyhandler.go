// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.1

package policy

import (
	"net/http"

	"github.com/wati/config-center/apps/api/internal/logic/policy"
	"github.com/wati/config-center/apps/api/internal/svc"
	"github.com/wati/config-center/apps/api/internal/types"
	"github.com/zeromicro/go-zero/rest/httpx"
)

func EvaluatePolicyHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.PolicyEvaluateRequest
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		l := policy.NewEvaluatePolicyLogic(r.Context(), svcCtx)
		resp, err := l.EvaluatePolicy(&req)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
