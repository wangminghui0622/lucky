package logic

import (
	"context"
	"encoding/json"

	"lucky/apps/identity/identity"
	"lucky/apps/identity/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
)

type UpdateUserFinanceLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewUpdateUserFinanceLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdateUserFinanceLogic {
	return &UpdateUserFinanceLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func (l *UpdateUserFinanceLogic) UpdateUserFinance(in *identity.UpdateUserFinanceReq) (*identity.UserFinance, error) {
	tenant, err := inviteTenant(l.ctx)
	if err != nil {
		return nil, err
	}
	payload, _ := json.Marshal(in.Wallets)
	if err := l.svcCtx.DB.WithContext(l.ctx).Exec(`INSERT INTO user_finance_settings
		(tenant_id, user_id, wallet_settings_json, refund_limit_fen, refund_limit_count, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, NOW(), NOW())
		ON DUPLICATE KEY UPDATE wallet_settings_json=VALUES(wallet_settings_json),
			refund_limit_fen=VALUES(refund_limit_fen), refund_limit_count=VALUES(refund_limit_count), updated_at=NOW()`,
		tenant, in.UserId, string(payload), in.RefundLimitFen, in.RefundLimitCount).Error; err != nil {
		return nil, err
	}
	return &identity.UserFinance{
		UserId: in.UserId, Wallets: in.Wallets, RefundLimitFen: in.RefundLimitFen,
		RefundLimitCount: in.RefundLimitCount, EffectiveLimitFen: in.RefundLimitFen,
		EffectiveLimitCount: in.RefundLimitCount,
	}, nil
}
