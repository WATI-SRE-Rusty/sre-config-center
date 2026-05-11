// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.1

package auth

import (
	"net/http"

	"github.com/wati/config-center/apps/api/internal/logic/auth"
	"github.com/wati/config-center/apps/api/internal/svc"
	"github.com/zeromicro/go-zero/rest/httpx"
)

func GoogleStartHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		l := auth.NewGoogleStartLogic(r.Context(), svcCtx)
		err := l.GoogleStart(w, r)
		if err != nil {
			if writeAuthError(w, err) {
				return
			}
			httpx.ErrorCtx(r.Context(), w, err)
		}
	}
}
