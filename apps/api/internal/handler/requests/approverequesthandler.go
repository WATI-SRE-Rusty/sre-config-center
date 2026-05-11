// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.1

package requests

import (
	"net/http"

	"github.com/wati/config-center/apps/api/internal/logic/requests"
	"github.com/wati/config-center/apps/api/internal/svc"
	"github.com/wati/config-center/apps/api/internal/types"
	"github.com/zeromicro/go-zero/rest/httpx"
)

func ApproveRequestHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.RequestDecisionRequest
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		l := requests.NewApproveRequestLogic(r.Context(), svcCtx)
		resp, err := l.ApproveRequest(r, &req)
		if err != nil {
			if writeRequestsError(w, err) {
				return
			}
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
