// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package gacha

import (
	"net/http"

	"github.com/zeromicro/go-zero/rest/httpx"
	"lucky/apps/gateway/internal/logic/gacha"
	"lucky/apps/gateway/internal/svc"
)

// 赏池列表
func PoolListHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		l := gacha.NewPoolListLogic(r.Context(), svcCtx)
		resp, err := l.PoolList()
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
