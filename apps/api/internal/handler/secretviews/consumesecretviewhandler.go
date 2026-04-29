// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.1

package secretviews

import (
	"net/http"

	"github.com/wati/config-center/apps/api/internal/logic/secretviews"
	"github.com/wati/config-center/apps/api/internal/svc"
	"github.com/wati/config-center/apps/api/internal/types"
	"github.com/zeromicro/go-zero/rest/httpx"
)

func ConsumeSecretViewHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.SecretViewPath
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		l := secretviews.NewConsumeSecretViewLogic(r.Context(), svcCtx)
		resp, err := l.ConsumeSecretView(&req)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
