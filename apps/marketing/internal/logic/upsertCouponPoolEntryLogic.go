package logic

import (
	"context"
	"errors"

	"lucky/apps/marketing/internal/svc"
	"lucky/apps/marketing/marketing"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"gorm.io/gorm"
)

type UpsertCouponPoolEntryLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewUpsertCouponPoolEntryLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpsertCouponPoolEntryLogic {
	return &UpsertCouponPoolEntryLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func (l *UpsertCouponPoolEntryLogic) UpsertCouponPoolEntry(in *marketing.UpsertCouponPoolEntryRequest) (*marketing.CouponPoolEntry, error) {
	tenant := couponConsoleTenant(l.ctx, in.TenantId)
	entry := in.Entry
	if entry == nil {
		return nil, status.Error(codes.InvalidArgument, "entry required")
	}
	if entry.TemplateId == 0 {
		return nil, status.Error(codes.InvalidArgument, "templateId required")
	}
	if entry.Id == 0 && (entry.Count == 0 || entry.Count > 1000) {
		return nil, status.Error(codes.InvalidArgument, "count must be 1..1000")
	}
	if entry.DrawCount == 0 {
		return nil, status.Error(codes.InvalidArgument, "drawCount required")
	}
	var tpl couponTemplateVersionRow
	if err := l.svcCtx.DB.WithContext(l.ctx).Raw(`SELECT * FROM coupon_template_versions
		WHERE tenant_id=? AND template_id=? ORDER BY version DESC LIMIT 1`, tenant, entry.TemplateId).Scan(&tpl).Error; err != nil {
		return nil, err
	}
	if tpl.ID == 0 {
		return nil, status.Error(codes.NotFound, "coupon template not found")
	}
	if tpl.Kind < playerCouponKindFixedMinor || tpl.Kind > playerCouponKindCustomMinor {
		return nil, status.Error(codes.InvalidArgument, "template is not a usable coupon")
	}

	var entryID uint64
	err := l.svcCtx.DB.WithContext(l.ctx).Transaction(func(tx *gorm.DB) error {
		if entry.Id == 0 {
			res := tx.Exec(`INSERT INTO coupon_pool_entries
				(template_id, count, remaining_count, draw_count, start_at, enabled, created_at, updated_at, tenant_id)
				VALUES (?, ?, ?, ?, ?, ?, NOW(), NOW(), ?)`,
				entry.TemplateId, entry.Count, entry.Count, entry.DrawCount, entry.StartAtUnixMillis, boolToInt(entry.Enabled), tenant)
			if res.Error != nil {
				return res.Error
			}
			var inserted struct {
				ID uint64 `gorm:"column:id"`
			}
			if err := tx.Raw(`SELECT LAST_INSERT_ID() AS id`).Scan(&inserted).Error; err != nil {
				return err
			}
			entryID = inserted.ID
			return tx.Exec(`INSERT INTO coupon_ledger
				(entry_id, user_coupon_id, user_id, event_type, delta, before_count, after_count,
				 before_status, after_status, operator_type, operator_id, order_id, remark, created_at, tenant_id)
				VALUES (?, 0, 0, 'INIT', ?, 0, ?, ?, ?, 'ADMIN', 0, '', '创建券池', NOW(), ?)`,
				entryID, entry.Count, entry.Count,
				couponLedgerStatusNone, couponLedgerStatusNone, tenant).Error
		}
		var existing couponPoolEntryRow
		if err := tx.Raw(`SELECT id, template_id, count, remaining_count, draw_count, start_at, enabled, created_at, updated_at
			FROM coupon_pool_entries WHERE tenant_id=? AND id=? FOR UPDATE`, tenant, entry.Id).Scan(&existing).Error; err != nil {
			return err
		}
		if existing.ID == 0 {
			return gorm.ErrRecordNotFound
		}
		entryID = uint64(existing.ID)
		return tx.Exec(`UPDATE coupon_pool_entries SET template_id=?, draw_count=?, start_at=?, enabled=?, updated_at=NOW()
			WHERE tenant_id=? AND id=?`, entry.TemplateId, entry.DrawCount, entry.StartAtUnixMillis, boolToInt(entry.Enabled), tenant, entry.Id).Error
	})
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, status.Error(codes.NotFound, "coupon pool entry not found")
		}
		return nil, err
	}
	return NewGetCouponPoolEntryLogic(l.ctx, l.svcCtx).GetCouponPoolEntry(&marketing.GetCouponPoolEntryRequest{TenantId: tenant, Id: entryID})
}
