package logic

import (
	"context"

	"lucky/apps/ops/internal/svc"
	"lucky/apps/ops/ops"

	"github.com/zeromicro/go-zero/core/logx"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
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
	if err := l.svcCtx.DB.WithContext(l.ctx).Table("wallet_reset_config").
		Clauses(clause.OnConflict{DoUpdates: clause.Assignments(map[string]any{
			"enabled":          gorm.Expr("VALUES(enabled)"),
			"reset_amount_fen": gorm.Expr("VALUES(reset_amount_fen)"),
			"updated_at":       gorm.Expr("NOW()"),
		})}).
		Create(map[string]any{
			"id": 1, "tenant_id": tenant, "enabled": enabled,
			"reset_amount_fen": in.ResetAmountFen, "updated_at": gorm.Expr("NOW()"),
		}).Error; err != nil {
		return nil, err
	}
	return loadWalletResetTask(l.ctx, l.svcCtx, tenant)
}
