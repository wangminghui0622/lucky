package promotion

import (
	"context"

	"lucky/apps/admin-gateway/internal/svc"
	"lucky/apps/admin-gateway/internal/types"
	"lucky/apps/marketing/marketing"

	"github.com/zeromicro/go-zero/core/logx"
)

type GrantCouponsLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGrantCouponsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GrantCouponsLogic {
	return &GrantCouponsLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *GrantCouponsLogic) GrantCoupons(req *types.GrantCouponsReq) (*types.GrantCouponsResp, error) {
	reply, err := l.svcCtx.MarketingRpc.GrantCoupons(l.ctx, &marketing.GrantCouponsRequest{
		RequestId: req.RequestId, TenantId: uint64(req.TenantId), UserId: req.UserId,
		TemplateId: req.TemplateId, Count: req.Count, CustomAmountMinor: req.CustomAmountMinor,
		Source:      marketing.CouponGrantSource_COUPON_GRANT_SOURCE_CONSOLE,
		PoolEntryId: req.PoolEntryId, IgnoreStartAt: true,
	})
	if err != nil {
		return nil, err
	}
	out := &types.GrantCouponsResp{Coupons: make([]types.UserCoupon, 0, len(reply.Coupons))}
	for _, coupon := range reply.Coupons {
		out.Coupons = append(out.Coupons, toUserCoupon(coupon))
	}
	return out, nil
}
