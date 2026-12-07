package logic

import (
	"context"

	"lucky/apps/marketing/internal/svc"
	"lucky/apps/marketing/marketing"

	"github.com/google/uuid"
	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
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
	if err := l.svcCtx.DB.WithContext(l.ctx).Table("coupon_templates").
		Select("id").
		Where("tenant_id = ? AND template_no = ? AND status = ?",
			tenant, in.TemplateNo, couponTemplateStatusPublished).
		Limit(1).
		Scan(&templateID).Error; err != nil {
		return nil, err
	}
	if templateID <= 0 {
		return nil, status.Error(codes.NotFound, "coupon template not found")
	}
	var existing string
	if err := l.svcCtx.DB.WithContext(l.ctx).Table("user_coupons").
		Select("coupon_no").
		Where("tenant_id = ? AND user_id = ? AND template_no = ?", tenant, in.UserId, in.TemplateNo).
		Order("id DESC").
		Limit(1).
		Scan(&existing).Error; err != nil {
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
	if err := l.svcCtx.DB.WithContext(l.ctx).Table("user_coupons").
		Clauses(clause.OnConflict{DoUpdates: clause.Assignments(map[string]any{
			"coupon_no": gorm.Expr("VALUES(coupon_no)"),
		})}).
		Create(map[string]any{
			"tenant_id": tenant, "coupon_no": couponNo, "user_id": in.UserId,
			"template_no": in.TemplateNo, "status": userCouponStatusAvailable,
			"created_at": gorm.Expr("NOW()"), "updated_at": gorm.Expr("NOW()"),
		}).Error; err != nil {
		return nil, err
	}
	return &marketing.ClaimCouponResp{CouponNo: couponNo}, nil
}
