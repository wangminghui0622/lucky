package identity

import (
	"net/http"

	"lucky/apps/gateway/internal/logic/identity"
	"lucky/apps/gateway/internal/svc"
	"lucky/apps/gateway/internal/types"

	"github.com/zeromicro/go-zero/rest/httpx"
)

func WeChatLoginHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.WeChatLoginReq
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		resp, err := identity.NewWeChatLoginLogic(r.Context(), svcCtx).WeChatLogin(&req)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		httpx.OkJsonCtx(r.Context(), w, resp)
	}
}
