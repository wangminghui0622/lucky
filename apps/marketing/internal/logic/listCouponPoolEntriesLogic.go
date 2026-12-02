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
	var total struct {
		Count int64 `gorm:"column:count"`
	}
	if err := l.svcCtx.DB.WithContext(l.ctx).Raw(`SELECT COUNT(*) AS count FROM coupon_pool_entries WHERE tenant_id=?`, tenant).
		Scan(&total).Error; err != nil {
		return nil, err
	}
	var rows []couponPoolEntryRow
	if err := l.svcCtx.DB.WithContext(l.ctx).Raw(`
SELECT e.id, e.template_id, e.count, e.remaining_count, e.draw_count, e.start_at, e.enabled, e.created_at, e.updated_at,
       COALESCE(v.name, '') AS template_name
FROM coupon_pool_entries e
LEFT JOIN coupon_template_versions v ON v.tenant_id=e.tenant_id AND v.template_id=e.template_id
  AND v.version = (SELECT MAX(v2.version) FROM coupon_template_versions v2
                  WHERE v2.tenant_id=e.tenant_id AND v2.template_id=e.template_id)
WHERE e.tenant_id=?
ORDER BY e.id DESC LIMIT ? OFFSET ?`, tenant, pageSize, (page-1)*pageSize).Scan(&rows).Error; err != nil {
		return nil, err
	}
	entries := make([]*marketing.CouponPoolEntry, 0, len(rows))
	for i := range rows {
		entries = append(entries, rows[i].toProto())
	}
	return &marketing.ListCouponPoolEntriesReply{Entries: entries, Total: uint64(total.Count)}, nil
}
