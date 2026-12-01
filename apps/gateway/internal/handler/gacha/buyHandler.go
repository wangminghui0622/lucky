// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package gacha

import (
	"net/http"

	"github.com/zeromicro/go-zero/rest/httpx"
	"lucky/apps/gateway/internal/logic/gacha"
	"lucky/apps/gateway/internal/svc"
	"lucky/apps/gateway/internal/types"
)

// 购买抽赏（钱包同步出结果；外部支付返回支付参数）
func BuyHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.BuyReq
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		l := gacha.NewBuyLogic(r.Context(), svcCtx)
		resp, err := l.Buy(&req)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
