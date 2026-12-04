package logic

import (
	"context"

	"lucky/apps/ops/internal/svc"
	"lucky/apps/ops/ops"

	"github.com/zeromicro/go-zero/core/logx"
)

type UpdateWalletResetConfigLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewUpdateWalletResetConfigLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdateWalletResetConfigLogic {
	return &UpdateWalletResetConfigLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func (l *UpdateWalletResetConfigLogic) UpdateWalletResetConfig(in *ops.UpdateWalletResetConfigRequest) (*ops.WalletResetTask, error) {
	tenant := in.TenantId
	if tenant == 0 {
		tenant = authzTenant(l.ctx)
	}
	enabled := WalletResetDisabled
	if in.Enabled {
		enabled = WalletResetEnabled
	}
	if err := l.svcCtx.DB.WithContext(l.ctx).Exec(`INSERT INTO wallet_reset_config
		(id, tenant_id, enabled, reset_amount_fen, updated_at)
		VALUES (1, ?, ?, ?, NOW())
		ON DUPLICATE KEY UPDATE enabled=VALUES(enabled), reset_amount_fen=VALUES(reset_amount_fen), updated_at=NOW()`,
		tenant, enabled, in.ResetAmountFen).Error; err != nil {
		return nil, err
	}
	return loadWalletResetTask(l.ctx, l.svcCtx, tenant)
}
