package logic

import (
	"context"

	"lucky/apps/ops/internal/svc"
	"lucky/apps/ops/ops"
)

func loadWalletResetTask(ctx context.Context, svcCtx *svc.ServiceContext, tenant uint64) (*ops.WalletResetTask, error) {
	var config struct {
		Enabled        int32 `gorm:"column:enabled"`
		ResetAmountFen int64 `gorm:"column:reset_amount_fen"`
	}
	_ = svcCtx.DB.WithContext(ctx).Table("wallet_reset_config").
		Select("enabled, reset_amount_fen").
		Where("id = 1 AND tenant_id = ?", tenant).
		Limit(1).
		Scan(&config).Error
	var rows []struct {
		UserID     uint64 `gorm:"column:user_id"`
		Nickname   string `gorm:"column:nickname"`
		BalanceFen int64  `gorm:"column:balance_fen"`
	}
	if err := svcCtx.DB.WithContext(ctx).Table("gacha_ops.wallet_reset_user AS wru").
		Select("wru.user_id, COALESCE(u.nickname, '') AS nickname, COALESCE(w.available, 0) AS balance_fen").
		Joins("LEFT JOIN gacha_identity.user_users u ON u.tenant_id = wru.tenant_id AND u.id = wru.user_id").
		Joins("LEFT JOIN gacha_assets.wallet_accounts w ON w.tenant_id = wru.tenant_id AND w.user_id = wru.user_id AND w.wallet_kind = 1").
		Where("wru.tenant_id = ?", tenant).
		Order("wru.created_at ASC, wru.user_id ASC").
		Scan(&rows).Error; err != nil {
		return nil, err
	}
	out := &ops.WalletResetTask{
		Enabled: config.Enabled == WalletResetEnabled, ResetAmountFen: config.ResetAmountFen,
		Users: make([]*ops.WalletResetUser, 0, len(rows)),
	}
	for _, row := range rows {
		out.Users = append(out.Users, &ops.WalletResetUser{
			UserId: row.UserID, Nickname: row.Nickname, BalanceFen: row.BalanceFen,
		})
	}
	return out, nil
}
