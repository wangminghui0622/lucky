// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package promotion

import (
	"net/http"

	"github.com/zeromicro/go-zero/rest/httpx"
	"lucky/apps/admin-gateway/internal/logic/promotion"
	"lucky/apps/admin-gateway/internal/svc"
	"lucky/apps/admin-gateway/internal/types"
)

// 发布券模板（promotion.coupon_template:publish；X-Request-Id 幂等）
func PublishCouponTemplateHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := normalizeCouponTemplateBody(r); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		var req types.PublishCouponTemplateReq
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		req.RequestId = requestIdFrom(r)
		l := promotion.NewPublishCouponTemplateLogic(r.Context(), svcCtx)
		resp, err := l.PublishCouponTemplate(&req)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
