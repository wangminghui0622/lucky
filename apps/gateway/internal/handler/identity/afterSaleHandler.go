package identity

import (
	"net/http"

	"github.com/zeromicro/go-zero/rest/httpx"
	identitylogic "lucky/apps/gateway/internal/logic/identity"
	"lucky/apps/gateway/internal/svc"
	"lucky/apps/gateway/internal/types"
)

func AfterSaleOverviewHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		resp, err := identitylogic.NewAfterSaleLogic(r.Context(), svcCtx).Overview()
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}

func CreateAfterSaleHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.CreateAfterSaleReq
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		resp, err := identitylogic.NewAfterSaleLogic(r.Context(), svcCtx).Create(&req)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
