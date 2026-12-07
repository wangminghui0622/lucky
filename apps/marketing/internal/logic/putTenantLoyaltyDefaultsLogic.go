package logic

import (
	"context"

	"lucky/apps/marketing/internal/svc"
	"lucky/apps/marketing/marketing"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"gorm.io/gorm/clause"
)

type PutTenantLoyaltyDefaultsLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewPutTenantLoyaltyDefaultsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *PutTenantLoyaltyDefaultsLogic {
	return &PutTenantLoyaltyDefaultsLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func (l *PutTenantLoyaltyDefaultsLogic) PutTenantLoyaltyDefaults(in *marketing.PutTenantLoyaltyDefaultsRequest) (*marketing.TenantLoyaltyDefaults, error) {
	def := in.Defaults
	if def == nil {
		return nil, status.Error(codes.InvalidArgument, "defaults required")
	}
	tenant := couponConsoleTenant(l.ctx, def.TenantId)
	points := int64(def.LoyaltyPointsPerMajor)
	if points <= 0 {
		points = 10
	}
	maxBps := int64(def.MaxGrossBps)
	if maxBps <= 0 || maxBps > 10000 {
		maxBps = 7000
	}
	if err := l.svcCtx.DB.WithContext(l.ctx).Table("loyalty_offset_config").
		Clauses(clause.OnConflict{DoUpdates: clause.Assignments(map[string]any{
			"points_per_yuan": points, "max_ratio_bps": maxBps,
		})}).
		Create(map[string]any{
			"id": 1, "points_per_yuan": points, "max_ratio_bps": maxBps,
			"status": loyaltyOffsetConfigStatusEnabled, "tenant_id": tenant,
		}).Error; err != nil {
		return nil, err
	}
	return &marketing.TenantLoyaltyDefaults{TenantId: tenant, LoyaltyPointsPerMajor: uint64(points), MaxGrossBps: uint32(maxBps)}, nil
}
