package logic

import (
	"context"

	"lucky/apps/marketing/internal/svc"
	"lucky/apps/marketing/marketing"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type GetCouponPoolEntryLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewGetCouponPoolEntryLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetCouponPoolEntryLogic {
	return &GetCouponPoolEntryLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func (l *GetCouponPoolEntryLogic) GetCouponPoolEntry(in *marketing.GetCouponPoolEntryRequest) (*marketing.CouponPoolEntry, error) {
	tenant := couponConsoleTenant(l.ctx, in.TenantId)
	var row couponPoolEntryRow
	if err := l.svcCtx.DB.WithContext(l.ctx).Table("coupon_pool_entries AS e").
		Select(`e.id, e.template_id, e.count, e.remaining_count, e.draw_count, e.start_at, e.enabled, e.created_at, e.updated_at,
			COALESCE(v.name, '') AS template_name`).
		Joins(`LEFT JOIN coupon_template_versions v ON v.tenant_id = e.tenant_id AND v.template_id = e.template_id
			AND v.version = (SELECT MAX(v2.version) FROM coupon_template_versions v2
				WHERE v2.tenant_id = e.tenant_id AND v2.template_id = e.template_id)`).
		Where("e.tenant_id = ? AND e.id = ?", tenant, in.Id).
		Limit(1).
		Find(&row).Error; err != nil {
		return nil, err
	}
	if row.ID == 0 {
		return nil, status.Error(codes.NotFound, "coupon pool entry not found")
	}
	return row.toProto(), nil
}
