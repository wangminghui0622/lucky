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
	query := l.svcCtx.DB.WithContext(l.ctx).Table("coupon_ledger").Where("tenant_id = ?", tenant)
	if in.EntryId > 0 {
		query = query.Where("entry_id = ?", in.EntryId)
	}
	if in.UserCouponId > 0 {
		query = query.Where("user_coupon_id = ?", in.UserCouponId)
	}
	if in.UserId > 0 {
		query = query.Where("user_id = ?", in.UserId)
	}
	if in.OrderId != "" {
		query = query.Where("order_id = ?", in.OrderId)
	}
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, err
	}
	var rows []couponLedgerRow
	if err := query.
		Select(`id, entry_id, user_coupon_id, user_id, event_type, delta, before_count, after_count,
			before_status, after_status, operator_type, operator_id, order_id, remark, created_at`).
		Order("id DESC").
		Limit(pageSize).
		Offset((page - 1) * pageSize).
		Scan(&rows).Error; err != nil {
		return nil, err
	}
	out := &marketing.ListCouponLedgerReply{Entries: make([]*marketing.CouponLedgerEntry, 0, len(rows)), Total: uint64(total)}
	for i := range rows {
		out.Entries = append(out.Entries, rows[i].toProto())
	}
	return out, nil
}
