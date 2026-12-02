package logic

import (
	"context"

	"lucky/apps/ops/internal/svc"
	"lucky/apps/ops/ops"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetRefundAutoConfigLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewGetRefundAutoConfigLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetRefundAutoConfigLogic {
	return &GetRefundAutoConfigLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func (l *GetRefundAutoConfigLogic) GetRefundAutoConfig(in *ops.GetRefundAutoConfigRequest) (*ops.RefundAutoConfig, error) {
	tenant := in.TenantId
	if tenant == 0 {
		tenant = authzTenant(l.ctx)
	}
	var row struct {
		RemainingAmountFen int64  `gorm:"column:remaining_amount_fen"`
		AuditLimitFen      int64  `gorm:"column:audit_limit_fen"`
		DelaySeconds       int64  `gorm:"column:delay_seconds"`
		AlternateCount     uint32 `gorm:"column:alternate_count"`
		AlternateAmountFen int64  `gorm:"column:alternate_amount_fen"`
	}
	_ = l.svcCtx.DB.WithContext(l.ctx).Raw(`SELECT remaining_amount_fen, audit_limit_fen, delay_seconds,
		alternate_count, alternate_amount_fen FROM refund_auto_config WHERE id=1 AND tenant_id=?`, tenant).Scan(&row).Error
	return &ops.RefundAutoConfig{
		TenantId: tenant, RemainingAmountFen: row.RemainingAmountFen, AuditLimitFen: row.AuditLimitFen,
		DelaySeconds: row.DelaySeconds, AlternateCount: row.AlternateCount, AlternateAmountFen: row.AlternateAmountFen,
	}, nil
}
