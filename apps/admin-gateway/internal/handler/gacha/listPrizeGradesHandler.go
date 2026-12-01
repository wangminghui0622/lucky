package gacha

import (
	"net/http"

	"lucky/apps/admin-gateway/internal/logic/gacha"
	"lucky/apps/admin-gateway/internal/svc"

	"github.com/zeromicro/go-zero/rest/httpx"
)

func ListPrizeGradesHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		resp := gacha.NewListPrizeGradesLogic(r.Context(), svcCtx).ListPrizeGrades()
		httpx.OkJsonCtx(r.Context(), w, resp)
	}
}
