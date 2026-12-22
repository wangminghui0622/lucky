package logic

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"strings"

	"lucky/apps/marketing/internal/svc"
	"lucky/apps/marketing/marketing"

	"github.com/google/uuid"
	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type GrantPlayCouponLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewGrantPlayCouponLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GrantPlayCouponLogic {
	return &GrantPlayCouponLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func playCouponNo(requestID string) string {
	const prefix = "uc_"
	if len(requestID) <= 64-len(prefix) {
		return prefix + requestID
	}
	sum := sha256.Sum256([]byte(requestID))
	return prefix + hex.EncodeToString(sum[:20])
}

// GrantPlayCoupon grants a coupon to a player idempotently using
// coupon_no = "uc_" + requestId.
func (l *GrantPlayCouponLogic) GrantPlayCoupon(in *marketing.GrantPlayCouponReq) (*marketing.GrantPlayCouponResp, error) {
	tenant, err := couponTenant(l.ctx)
	if err != nil {
		return nil, err
	}
	if in.UserId <= 0 || strings.TrimSpace(in.TemplateNo) == "" {
		return nil, status.Error(codes.InvalidArgument, "user_id and template_no required")
	}
	templateNo := strings.TrimSpace(in.TemplateNo)
	var templateID int64
	if err := l.svcCtx.DB.WithContext(l.ctx).Table("coupon_templates").
		Select("id").
		Where("tenant_id = ? AND template_no = ? AND status = ?", tenant, templateNo, couponTemplateStatusPublished).
		Limit(1).Scan(&templateID).Error; err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	if templateID <= 0 {
		return nil, status.Error(codes.NotFound, "coupon template not found")
	}
	requestID := strings.TrimSpace(in.RequestId)
	if requestID == "" {
		requestID = uuid.NewString()
	}
	couponNo := playCouponNo(requestID)
	var existing string
	if err := l.svcCtx.DB.WithContext(l.ctx).Table("user_coupons").
		Select("coupon_no").Where("tenant_id = ? AND coupon_no = ?", tenant, couponNo).
		Limit(1).Scan(&existing).Error; err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	if existing != "" {
		return &marketing.GrantPlayCouponResp{CouponNo: existing}, nil
	}
	if err := l.svcCtx.DB.WithContext(l.ctx).Table("user_coupons").
		Clauses(clause.OnConflict{DoNothing: true}).
		Create(map[string]any{
			"tenant_id": tenant, "coupon_no": couponNo, "user_id": in.UserId,
			"template_no": templateNo, "status": userCouponStatusAvailable,
			"created_at": gorm.Expr("NOW()"), "updated_at": gorm.Expr("NOW()"),
		}).Error; err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	return &marketing.GrantPlayCouponResp{CouponNo: couponNo}, nil
}
