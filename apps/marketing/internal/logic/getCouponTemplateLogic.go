package logic

import (
	"context"

	"lucky/apps/marketing/internal/svc"
	"lucky/apps/marketing/marketing"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type GetCouponTemplateLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewGetCouponTemplateLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetCouponTemplateLogic {
	return &GetCouponTemplateLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func (l *GetCouponTemplateLogic) GetCouponTemplate(in *marketing.GetCouponTemplateRequest) (*marketing.CouponTemplate, error) {
	if in.TemplateId == 0 {
		return nil, status.Error(codes.InvalidArgument, "templateId required")
	}
	tenant := couponConsoleTenant(l.ctx, in.TenantId)
	var row couponTemplateVersionRow
	if err := l.svcCtx.DB.WithContext(l.ctx).Table("coupon_template_versions").
		Where("tenant_id = ? AND template_id = ?", tenant, in.TemplateId).
		Order("version DESC").
		Limit(1).
		Find(&row).Error; err != nil {
		return nil, err
	}
	if row.ID == 0 {
		return nil, status.Error(codes.NotFound, "coupon template not found")
	}
	return row.toProto(tenant), nil
}
