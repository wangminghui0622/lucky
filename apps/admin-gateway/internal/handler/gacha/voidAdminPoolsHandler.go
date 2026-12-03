package gacha

import (
	"net/http"

	"github.com/zeromicro/go-zero/rest/httpx"

	gachalogic "lucky/apps/admin-gateway/internal/logic/gacha"
	"lucky/apps/admin-gateway/internal/svc"
	"lucky/apps/admin-gateway/internal/types"
)

func VoidAdminPoolsHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.VoidAdminPoolsReq
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		resp, err := gachalogic.NewVoidAdminPoolsLogic(r.Context(), svcCtx).VoidAdminPools(&req)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		httpx.OkJsonCtx(r.Context(), w, resp)
	}
}
