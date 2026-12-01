// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package promotion

import (
	"context"

	"lucky/apps/admin-gateway/internal/svc"
	"lucky/apps/admin-gateway/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type GrantCouponsLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 发放优惠券（promotion.user_coupon:grant；X-Request-Id 幂等）
func NewGrantCouponsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GrantCouponsLogic {
	return &GrantCouponsLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GrantCouponsLogic) GrantCoupons(req *types.GrantCouponsReq) (resp *types.PromotionResp, err error) {
	// todo: add your logic here and delete this line

	return
}
