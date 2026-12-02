package logic

import (
	"context"

	"lucky/apps/marketing/internal/svc"
	"lucky/apps/marketing/marketing"

	"github.com/zeromicro/go-zero/core/logx"
)

type ListCouponLedgerLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewListCouponLedgerLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListCouponLedgerLogic {
	return &ListCouponLedgerLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func (l *ListCouponLedgerLogic) ListCouponLedger(in *marketing.ListCouponLedgerRequest) (*marketing.ListCouponLedgerReply, error) {
	tenant := couponConsoleTenant(l.ctx, in.TenantId)
	page := int(in.Page)
	if page <= 0 {
		page = 1
	}
	pageSize := int(in.PageSize)
	if pageSize <= 0 {
		pageSize = 20
	}
	if pageSize > 100 {
		pageSize = 100
	}
	where := "tenant_id=?"
	args := []any{tenant}
	if in.EntryId > 0 {
		where += " AND entry_id=?"
		args = append(args, in.EntryId)
	}
	if in.UserCouponId > 0 {
		where += " AND user_coupon_id=?"
		args = append(args, in.UserCouponId)
	}
	if in.UserId > 0 {
		where += " AND user_id=?"
		args = append(args, in.UserId)
	}
	if in.OrderId != "" {
		where += " AND order_id=?"
		args = append(args, in.OrderId)
	}
	var total struct {
		Count int64 `gorm:"column:count"`
	}
	if err := l.svcCtx.DB.WithContext(l.ctx).Raw(`SELECT COUNT(*) AS count FROM coupon_ledger WHERE `+where, args...).
		Scan(&total).Error; err != nil {
		return nil, err
	}
	var rows []couponLedgerRow
	query := `SELECT id, entry_id, user_coupon_id, user_id, event_type, delta, before_count, after_count,
		before_status, after_status, operator_type, operator_id, order_id, remark, created_at
		FROM coupon_ledger WHERE ` + where + ` ORDER BY id DESC LIMIT ? OFFSET ?`
	queryArgs := append(append([]any{}, args...), pageSize, (page-1)*pageSize)
	if err := l.svcCtx.DB.WithContext(l.ctx).Raw(query, queryArgs...).Scan(&rows).Error; err != nil {
		return nil, err
	}
	out := &marketing.ListCouponLedgerReply{Entries: make([]*marketing.CouponLedgerEntry, 0, len(rows)), Total: uint64(total.Count)}
	for i := range rows {
		out.Entries = append(out.Entries, rows[i].toProto())
	}
	return out, nil
}
