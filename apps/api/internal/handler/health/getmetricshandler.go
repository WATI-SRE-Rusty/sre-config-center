// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.1

package health

import (
	"net/http"

	"github.com/wati/config-center/apps/api/internal/logic/health"
	"github.com/wati/config-center/apps/api/internal/svc"
	"github.com/zeromicro/go-zero/rest/httpx"
)

func GetMetricsHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		l := health.NewGetMetricsLogic(r.Context(), svcCtx)
		resp, err := l.GetMetrics()
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
