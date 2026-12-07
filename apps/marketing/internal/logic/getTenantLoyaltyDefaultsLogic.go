package logic

import (
	"context"

	"lucky/apps/marketing/internal/svc"
	"lucky/apps/marketing/marketing"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetTenantLoyaltyDefaultsLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewGetTenantLoyaltyDefaultsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetTenantLoyaltyDefaultsLogic {
	return &GetTenantLoyaltyDefaultsLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func (l *GetTenantLoyaltyDefaultsLogic) GetTenantLoyaltyDefaults(in *marketing.GetTenantLoyaltyDefaultsRequest) (*marketing.TenantLoyaltyDefaults, error) {
	tenant := couponConsoleTenant(l.ctx, in.TenantId)
	var row struct {
		PointsPerYuan int64 `gorm:"column:points_per_yuan"`
		MaxRatioBps   int64 `gorm:"column:max_ratio_bps"`
	}
	if err := l.svcCtx.DB.WithContext(l.ctx).Table("loyalty_offset_config").
		Select("points_per_yuan, max_ratio_bps").
		Where("tenant_id = ?", tenant).
		Order("id").
		Limit(1).
		Find(&row).Error; err != nil {
		return nil, err
	}
	if row.PointsPerYuan == 0 {
		row.PointsPerYuan = 10
	}
	if row.MaxRatioBps == 0 {
		row.MaxRatioBps = 7000
	}
	return &marketing.TenantLoyaltyDefaults{
		TenantId: tenant, LoyaltyPointsPerMajor: uint64(row.PointsPerYuan), MaxGrossBps: uint32(row.MaxRatioBps),
	}, nil
}
