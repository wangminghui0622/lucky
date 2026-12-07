package logic

import (
	"context"
	"encoding/json"

	"lucky/apps/identity/identity"
	"lucky/apps/identity/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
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
	if err := l.svcCtx.DB.WithContext(l.ctx).Table("user_finance_settings").
		Clauses(clause.OnConflict{DoUpdates: clause.Assignments(map[string]any{
			"wallet_settings_json": string(payload), "refund_limit_fen": in.RefundLimitFen,
			"refund_limit_count": in.RefundLimitCount, "updated_at": gorm.Expr("NOW()"),
		})}).
		Create(map[string]any{
			"tenant_id": tenant, "user_id": in.UserId, "wallet_settings_json": string(payload),
			"refund_limit_fen": in.RefundLimitFen, "refund_limit_count": in.RefundLimitCount,
			"created_at": gorm.Expr("NOW()"), "updated_at": gorm.Expr("NOW()"),
		}).Error; err != nil {
		return nil, err
	}
	return &identity.UserFinance{
		UserId: in.UserId, Wallets: in.Wallets, RefundLimitFen: in.RefundLimitFen,
		RefundLimitCount: in.RefundLimitCount, EffectiveLimitFen: in.RefundLimitFen,
		EffectiveLimitCount: in.RefundLimitCount,
	}, nil
}
