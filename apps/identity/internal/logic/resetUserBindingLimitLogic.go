package logic

import (
	"context"

	"lucky/apps/identity/identity"
	"lucky/apps/identity/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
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
	_ = l.svcCtx.DB.WithContext(l.ctx).Table("user_finance_settings").
		Clauses(clause.OnConflict{DoUpdates: clause.Assignments(map[string]any{
			column: gorm.Expr("NOW()"), "updated_at": gorm.Expr("NOW()"),
		})}).
		Create(map[string]any{
			"tenant_id": tenant, "user_id": in.UserId, "wallet_settings_json": "[]",
			"refund_limit_fen": 0, "refund_limit_count": 0,
			column: gorm.Expr("NOW()"), "created_at": gorm.Expr("NOW()"), "updated_at": gorm.Expr("NOW()"),
		}).Error
	return &identity.ResetUserBindingLimitResp{}, nil
}
