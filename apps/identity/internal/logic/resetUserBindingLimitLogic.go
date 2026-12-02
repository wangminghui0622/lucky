package logic

import (
	"context"

	"lucky/apps/identity/identity"
	"lucky/apps/identity/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
)

type ResetUserBindingLimitLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewResetUserBindingLimitLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ResetUserBindingLimitLogic {
	return &ResetUserBindingLimitLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func (l *ResetUserBindingLimitLogic) ResetUserBindingLimit(in *identity.ResetUserBindingLimitReq) (*identity.ResetUserBindingLimitResp, error) {
	tenant, err := inviteTenant(l.ctx)
	if err != nil {
		return nil, err
	}
	column := "sms_limit_reset_at"
	if in.Kind == "realname" {
		column = "realname_limit_reset_at"
	}
	_ = l.svcCtx.DB.WithContext(l.ctx).Exec(`INSERT INTO user_finance_settings
		(tenant_id, user_id, wallet_settings_json, refund_limit_fen, refund_limit_count, `+column+`, created_at, updated_at)
		VALUES (?, ?, '[]', 0, 0, NOW(), NOW(), NOW())
		ON DUPLICATE KEY UPDATE `+column+`=NOW(), updated_at=NOW()`, tenant, in.UserId).Error
	return &identity.ResetUserBindingLimitResp{}, nil
}
