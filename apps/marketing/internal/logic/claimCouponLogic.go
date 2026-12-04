package logic

import (
	"context"

	"lucky/apps/marketing/internal/svc"
	"lucky/apps/marketing/marketing"

	"github.com/google/uuid"
	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type ClaimCouponLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewClaimCouponLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ClaimCouponLogic {
	return &ClaimCouponLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func (l *ClaimCouponLogic) ClaimCoupon(in *marketing.ClaimCouponReq) (*marketing.ClaimCouponResp, error) {
	tenant, err := couponTenant(l.ctx)
	if err != nil {
		return nil, err
	}
	if in.UserId <= 0 || in.TemplateNo == "" {
		return nil, status.Error(codes.InvalidArgument, "user_id and template_no required")
	}
	var templateID int64
	if err := l.svcCtx.DB.WithContext(l.ctx).Raw(`SELECT id FROM coupon_templates
		WHERE tenant_id=? AND template_no=? AND status=?`,
		tenant, in.TemplateNo, couponTemplateStatusPublished).Scan(&templateID).Error; err != nil {
		return nil, err
	}
	if templateID <= 0 {
		return nil, status.Error(codes.NotFound, "coupon template not found")
	}
	var existing string
	if err := l.svcCtx.DB.WithContext(l.ctx).Raw(`SELECT coupon_no FROM user_coupons
		WHERE tenant_id=? AND user_id=? AND template_no=? ORDER BY id DESC LIMIT 1`,
		tenant, in.UserId, in.TemplateNo).Scan(&existing).Error; err != nil {
		return nil, err
	}
	if existing != "" {
		return &marketing.ClaimCouponResp{CouponNo: existing}, nil
	}
	claimID := in.ClaimRequestId
	if claimID == "" {
		claimID = uuid.NewString()
	}
	couponNo := "uc_" + claimID
	if err := l.svcCtx.DB.WithContext(l.ctx).Exec(`INSERT INTO user_coupons
		(tenant_id, coupon_no, user_id, template_no, status, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, NOW(), NOW())
		ON DUPLICATE KEY UPDATE coupon_no=VALUES(coupon_no)`,
		tenant, couponNo, in.UserId, in.TemplateNo, userCouponStatusAvailable).Error; err != nil {
		return nil, err
	}
	return &marketing.ClaimCouponResp{CouponNo: couponNo}, nil
}
