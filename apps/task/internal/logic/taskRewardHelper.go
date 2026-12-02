package logic

import (
	"context"
	"strconv"
	"strings"

	"lucky/apps/marketing/marketing"
	"lucky/apps/task/internal/svc"
	"lucky/pkg/utils/tenantctx"
)

func grantTaskReward(ctx context.Context, svcCtx *svc.ServiceContext, tenant, userID uint64, templateID string, count uint32, requestID string) error {
	if strings.TrimSpace(templateID) == "" || count == 0 {
		return nil
	}
	ctx = tenantctx.WithTenant(ctx, int64(tenant))
	if strings.HasPrefix(templateID, "CONSOLE-") {
		templateIDNumber, err := strconv.ParseUint(strings.TrimPrefix(templateID, "CONSOLE-"), 10, 64)
		if err == nil && templateIDNumber > 0 {
			_, err = svcCtx.MarketingRpc.GrantCoupons(ctx, &marketing.GrantCouponsRequest{
				RequestId: "task:" + requestID, TenantId: tenant, UserId: userID,
				TemplateId: templateIDNumber, Count: count,
				Source:        marketing.CouponGrantSource_COUPON_GRANT_SOURCE_CHECKOUT_REWARD,
				IgnoreStartAt: true,
			})
			return err
		}
	}
	_, err := svcCtx.MarketingRpc.ClaimCoupon(ctx, &marketing.ClaimCouponReq{
		UserId: int64(userID), TemplateNo: templateID, ClaimRequestId: requestID,
	})
	return err
}
