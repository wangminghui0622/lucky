package logic

import (
	"context"

	"lucky/apps/marketing/internal/svc"
	"lucky/apps/marketing/marketing"

	"github.com/zeromicro/go-zero/core/logx"
)

type GrantPlayCouponLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewGrantPlayCouponLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GrantPlayCouponLogic {
	return &GrantPlayCouponLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// GrantPlayCoupon 玩法结算发券：coupon_no="uc_"+requestId 幂等（撞键读回原券）
func (l *GrantPlayCouponLogic) GrantPlayCoupon(in *marketing.GrantPlayCouponReq) (*marketing.GrantPlayCouponResp, error) {
	// todo: add your logic here and delete this line

	return &marketing.GrantPlayCouponResp{}, nil
}
