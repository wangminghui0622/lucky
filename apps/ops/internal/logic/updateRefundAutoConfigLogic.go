package logic

import (
	"context"

	"lucky/apps/ops/internal/svc"
	"lucky/apps/ops/ops"

	"github.com/zeromicro/go-zero/core/logx"
)

type UpdateRefundAutoConfigLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewUpdateRefundAutoConfigLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdateRefundAutoConfigLogic {
	return &UpdateRefundAutoConfigLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func (l *UpdateRefundAutoConfigLogic) UpdateRefundAutoConfig(in *ops.UpdateRefundAutoConfigRequest) (*ops.RefundAutoConfig, error) {
	config := in.Config
	if config == nil {
		config = &ops.RefundAutoConfig{}
	}
	tenant := config.TenantId
	if tenant == 0 {
		tenant = authzTenant(l.ctx)
	}
	if err := l.svcCtx.DB.WithContext(l.ctx).Exec(`INSERT INTO refund_auto_config
		(id, tenant_id, remaining_amount_fen, audit_limit_fen, delay_seconds, alternate_count, alternate_amount_fen, updated_at)
		VALUES (1, ?, ?, ?, ?, ?, ?, NOW())
		ON DUPLICATE KEY UPDATE remaining_amount_fen=VALUES(remaining_amount_fen), audit_limit_fen=VALUES(audit_limit_fen),
		delay_seconds=VALUES(delay_seconds), alternate_count=VALUES(alternate_count),
		alternate_amount_fen=VALUES(alternate_amount_fen), updated_at=NOW()`,
		tenant, config.RemainingAmountFen, config.AuditLimitFen, config.DelaySeconds,
		config.AlternateCount, config.AlternateAmountFen).Error; err != nil {
		return nil, err
	}
	return &ops.RefundAutoConfig{
		TenantId: tenant, RemainingAmountFen: config.RemainingAmountFen, AuditLimitFen: config.AuditLimitFen,
		DelaySeconds: config.DelaySeconds, AlternateCount: config.AlternateCount, AlternateAmountFen: config.AlternateAmountFen,
	}, nil
}
