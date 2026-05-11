// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.1

package registry

import (
	"net/http"

	"github.com/wati/config-center/apps/api/internal/logic/registry"
	"github.com/wati/config-center/apps/api/internal/svc"
	"github.com/wati/config-center/apps/api/internal/types"
	"github.com/zeromicro/go-zero/rest/httpx"
)

func ListEnvironmentSourcesHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.EnvironmentPath
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		l := registry.NewListEnvironmentSourcesLogic(r.Context(), svcCtx)
		resp, err := l.ListEnvironmentSources(r, &req)
		if err != nil {
			if writeRegistryError(w, err) {
				return
			}
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
