package logic

import (
	"context"
	"encoding/json"

	"lucky/apps/identity/identity"
	"lucky/apps/identity/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetUserFinanceLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewGetUserFinanceLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetUserFinanceLogic {
	return &GetUserFinanceLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func defaultWallets() []*identity.WalletSetting {
	return []*identity.WalletSetting{
		{Kind: 1, Enabled: true, Balance: "0.00"},
		{Kind: 2, Enabled: true, Balance: "0.00"},
	}
}

func (l *GetUserFinanceLogic) GetUserFinance(in *identity.GetUserFinanceReq) (*identity.UserFinance, error) {
	tenant, err := inviteTenant(l.ctx)
	if err != nil {
		return nil, err
	}
	var row struct {
		Settings string `gorm:"column:wallet_settings_json"`
		LimitFen int64  `gorm:"column:refund_limit_fen"`
		LimitCnt int32  `gorm:"column:refund_limit_count"`
	}
	res := l.svcCtx.DB.WithContext(l.ctx).Table("user_finance_settings").
		Select("wallet_settings_json, refund_limit_fen, refund_limit_count").
		Where("tenant_id = ? AND user_id = ?", tenant, in.UserId).
		Limit(1).
		Find(&row)
	out := &identity.UserFinance{UserId: in.UserId, Wallets: defaultWallets(), EffectiveLimitFen: row.LimitFen, EffectiveLimitCount: row.LimitCnt}
	if res.Error == nil && res.RowsAffected > 0 {
		out.RefundLimitFen = row.LimitFen
		out.RefundLimitCount = row.LimitCnt
		var wallets []*identity.WalletSetting
		if row.Settings != "" && json.Unmarshal([]byte(row.Settings), &wallets) == nil && len(wallets) > 0 {
			out.Wallets = wallets
		}
	}
	return out, nil
}
