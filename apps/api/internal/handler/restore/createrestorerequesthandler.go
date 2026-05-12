// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.1

package restore

import (
	"net/http"

	"github.com/wati/config-center/apps/api/internal/logic/restore"
	"github.com/wati/config-center/apps/api/internal/svc"
	"github.com/wati/config-center/apps/api/internal/types"
	"github.com/zeromicro/go-zero/rest/httpx"
)

func CreateRestoreRequestHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.RestoreRequestBody
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		l := restore.NewCreateRestoreRequestLogic(r.Context(), svcCtx)
		resp, err := l.CreateRestoreRequest(r, &req)
		if err != nil {
			writeRestoreError(r, w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
