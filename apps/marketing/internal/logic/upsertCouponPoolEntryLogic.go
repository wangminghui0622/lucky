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
	if err := l.svcCtx.DB.WithContext(l.ctx).Table("coupon_template_versions").
		Where("tenant_id = ? AND template_id = ?", tenant, entry.TemplateId).
		Order("version DESC").
		Limit(1).
		Scan(&tpl).Error; err != nil {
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
			poolEntry := struct {
				ID             uint64 `gorm:"column:id;primaryKey"`
				TemplateID     uint64 `gorm:"column:template_id"`
				Count          uint32 `gorm:"column:count"`
				RemainingCount uint32 `gorm:"column:remaining_count"`
				DrawCount      uint32 `gorm:"column:draw_count"`
				StartAt        int64  `gorm:"column:start_at"`
				Enabled        int32  `gorm:"column:enabled"`
				TenantID       uint64 `gorm:"column:tenant_id"`
			}{
				TemplateID: entry.TemplateId, Count: entry.Count, RemainingCount: entry.Count,
				DrawCount: entry.DrawCount, StartAt: entry.StartAtUnixMillis,
				Enabled: boolToInt(entry.Enabled), TenantID: tenant,
			}
			if err := tx.Table("coupon_pool_entries").Create(&poolEntry).Error; err != nil {
				return err
			}
			entryID = poolEntry.ID
			return tx.Table("coupon_ledger").Create(map[string]any{
				"entry_id": entryID, "user_coupon_id": 0, "user_id": 0, "event_type": "INIT",
				"delta": entry.Count, "before_count": 0, "after_count": entry.Count,
				"before_status": couponLedgerStatusNone, "after_status": couponLedgerStatusNone,
				"operator_type": "ADMIN", "operator_id": 0, "order_id": "", "remark": "创建券池",
				"created_at": gorm.Expr("NOW()"), "tenant_id": tenant,
			}).Error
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
		return tx.Table("coupon_pool_entries").
			Where("tenant_id = ? AND id = ?", tenant, entry.Id).
			Updates(map[string]any{
				"template_id": entry.TemplateId, "draw_count": entry.DrawCount,
				"start_at": entry.StartAtUnixMillis, "enabled": boolToInt(entry.Enabled),
				"updated_at": gorm.Expr("NOW()"),
			}).Error
	})
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, status.Error(codes.NotFound, "coupon pool entry not found")
		}
		return nil, err
	}
	return NewGetCouponPoolEntryLogic(l.ctx, l.svcCtx).GetCouponPoolEntry(&marketing.GetCouponPoolEntryRequest{TenantId: tenant, Id: entryID})
}
