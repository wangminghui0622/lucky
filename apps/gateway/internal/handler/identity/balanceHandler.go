// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package identity

import (
	"net/http"

	"github.com/zeromicro/go-zero/rest/httpx"
	"lucky/apps/gateway/internal/logic/identity"
	"lucky/apps/gateway/internal/svc"
)

// 余额查询
func BalanceHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		l := identity.NewBalanceLogic(r.Context(), svcCtx)
		resp, err := l.Balance()
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
