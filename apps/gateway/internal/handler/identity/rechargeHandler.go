// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package identity

import (
	"net/http"

	"github.com/zeromicro/go-zero/rest/httpx"
	"lucky/apps/gateway/internal/logic/identity"
	"lucky/apps/gateway/internal/svc"
	"lucky/apps/gateway/internal/types"
)

// 充值（mock，直接加款）
func RechargeHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.RechargeReq
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		l := identity.NewRechargeLogic(r.Context(), svcCtx)
		resp, err := l.Recharge(&req)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
