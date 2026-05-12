// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.1

package versions

import (
	"net/http"

	"github.com/wati/config-center/apps/api/internal/logic/versions"
	"github.com/wati/config-center/apps/api/internal/svc"
	"github.com/wati/config-center/apps/api/internal/types"
	"github.com/zeromicro/go-zero/rest/httpx"
)

func ListSourceVersionsHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.SourceVersionsPath
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		l := versions.NewListSourceVersionsLogic(r.Context(), svcCtx)
		resp, err := l.ListSourceVersions(r, &req)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
