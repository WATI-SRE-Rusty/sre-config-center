// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.1

package registry

import (
	"net/http"

	"github.com/wati/config-center/apps/api/internal/logic/registry"
	"github.com/wati/config-center/apps/api/internal/svc"
	"github.com/zeromicro/go-zero/rest/httpx"
)

func ListServicesHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		l := registry.NewListServicesLogic(r.Context(), svcCtx)
		resp, err := l.ListServices(r)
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
