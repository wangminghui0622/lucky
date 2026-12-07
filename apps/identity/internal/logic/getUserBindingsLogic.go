package logic

import (
	"context"

	"lucky/apps/identity/identity"
	"lucky/apps/identity/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetUserBindingsLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewGetUserBindingsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetUserBindingsLogic {
	return &GetUserBindingsLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func (l *GetUserBindingsLogic) GetUserBindings(in *identity.GetUserBindingsReq) (*identity.UserBindings, error) {
	tenant, err := inviteTenant(l.ctx)
	if err != nil {
		return nil, err
	}
	out := &identity.UserBindings{}
	var payments []struct {
		ID        int64  `gorm:"column:id"`
		CreatedAt int64  `gorm:"column:created_at"`
		UserID    int64  `gorm:"column:user_id"`
		Name      string `gorm:"column:name"`
		Account   string `gorm:"column:payment_account"`
	}
	_ = l.svcCtx.DB.WithContext(l.ctx).Table("user_payment_bindings").
		Select("id, UNIX_TIMESTAMP(created_at) AS created_at, user_id, name, payment_account").
		Where("tenant_id = ? AND user_id = ?", tenant, in.UserId).
		Order("id DESC").
		Scan(&payments).Error
	for _, p := range payments {
		out.Payments = append(out.Payments, &identity.PaymentBinding{
			Id: p.ID, CreatedAtUnixMillis: p.CreatedAt, UserId: p.UserID, Name: p.Name, PaymentAccount: p.Account,
		})
	}
	var realnames []struct {
		ID        int64  `gorm:"column:id"`
		CreatedAt int64  `gorm:"column:created_at"`
		UserID    int64  `gorm:"column:user_id"`
		Name      string `gorm:"column:name"`
		IDCard    string `gorm:"column:id_card"`
		Phone     string `gorm:"column:phone"`
	}
	_ = l.svcCtx.DB.WithContext(l.ctx).Table("user_realname_bindings").
		Select("id, UNIX_TIMESTAMP(created_at) AS created_at, user_id, name, id_card, phone").
		Where("tenant_id = ? AND user_id = ?", tenant, in.UserId).
		Order("id DESC").
		Scan(&realnames).Error
	for _, r := range realnames {
		out.Realnames = append(out.Realnames, &identity.RealnameBinding{
			Id: r.ID, CreatedAtUnixMillis: r.CreatedAt, UserId: r.UserID,
			Name: r.Name, IdCard: r.IDCard, Phone: r.Phone,
		})
	}
	return out, nil
}
