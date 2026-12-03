// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package risk

import (
	"net/http"

	"github.com/zeromicro/go-zero/rest/httpx"
	"lucky/apps/admin-gateway/internal/logic/risk"
	"lucky/apps/admin-gateway/internal/svc"
	"lucky/apps/admin-gateway/internal/types"
)

// 风控规则列表
func ListRiskRulesHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.ListRiskRulesReq
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		l := risk.NewListRiskRulesLogic(r.Context(), svcCtx)
		resp, err := l.ListRiskRules(&req)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
