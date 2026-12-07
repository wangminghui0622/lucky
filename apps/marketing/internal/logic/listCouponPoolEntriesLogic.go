package logic

import (
	"context"

	"lucky/apps/marketing/internal/svc"
	"lucky/apps/marketing/marketing"

	"github.com/zeromicro/go-zero/core/logx"
)

type ListCouponPoolEntriesLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewListCouponPoolEntriesLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListCouponPoolEntriesLogic {
	return &ListCouponPoolEntriesLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func (l *ListCouponPoolEntriesLogic) ListCouponPoolEntries(in *marketing.ListCouponPoolEntriesRequest) (*marketing.ListCouponPoolEntriesReply, error) {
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
	var total int64
	if err := l.svcCtx.DB.WithContext(l.ctx).Table("coupon_pool_entries").
		Where("tenant_id = ?", tenant).
		Count(&total).Error; err != nil {
		return nil, err
	}
	var rows []couponPoolEntryRow
	if err := l.svcCtx.DB.WithContext(l.ctx).Table("coupon_pool_entries AS e").
		Select(`e.id, e.template_id, e.count, e.remaining_count, e.draw_count, e.start_at, e.enabled, e.created_at, e.updated_at,
			COALESCE(v.name, '') AS template_name`).
		Joins(`LEFT JOIN coupon_template_versions v ON v.tenant_id = e.tenant_id AND v.template_id = e.template_id
			AND v.version = (SELECT MAX(v2.version) FROM coupon_template_versions v2
				WHERE v2.tenant_id = e.tenant_id AND v2.template_id = e.template_id)`).
		Where("e.tenant_id = ?", tenant).
		Order("e.id DESC").
		Limit(pageSize).
		Offset((page - 1) * pageSize).
		Scan(&rows).Error; err != nil {
		return nil, err
	}
	entries := make([]*marketing.CouponPoolEntry, 0, len(rows))
	for i := range rows {
		entries = append(entries, rows[i].toProto())
	}
	return &marketing.ListCouponPoolEntriesReply{Entries: entries, Total: uint64(total)}, nil
}
