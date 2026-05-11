// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.1

package users

import (
	"net/http"

	"github.com/wati/config-center/apps/api/internal/logic/users"
	"github.com/wati/config-center/apps/api/internal/svc"
	"github.com/zeromicro/go-zero/rest/httpx"
)

func ListUsersHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		l := users.NewListUsersLogic(r.Context(), svcCtx)
		resp, err := l.ListUsers(r)
		if err != nil {
			if writeUsersError(w, err) {
				return
			}
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
