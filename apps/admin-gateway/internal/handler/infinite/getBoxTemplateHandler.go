package infinite

import (
	"net/http"

	"github.com/zeromicro/go-zero/rest/httpx"
	"lucky/apps/admin-gateway/internal/logic/infinite"
	"lucky/apps/admin-gateway/internal/svc"
	"lucky/apps/admin-gateway/internal/types"
)

func GetBoxTemplateHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.InfiniteBoxTemplateReq
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		resp, err := infinite.NewGetBoxTemplateLogic(r.Context(), svcCtx).GetBoxTemplate(&req)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
