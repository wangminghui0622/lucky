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

type AdjustCouponPoolEntryLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewAdjustCouponPoolEntryLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AdjustCouponPoolEntryLogic {
	return &AdjustCouponPoolEntryLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func (l *AdjustCouponPoolEntryLogic) AdjustCouponPoolEntry(in *marketing.AdjustCouponPoolEntryRequest) (*marketing.CouponPoolEntry, error) {
	tenant := couponConsoleTenant(l.ctx, in.TenantId)
	if in.EntryId == 0 {
		return nil, status.Error(codes.InvalidArgument, "entryId required")
	}
	if in.Delta == 0 {
		return nil, status.Error(codes.InvalidArgument, "delta cannot be 0")
	}
	operatorType := in.OperatorType
	if operatorType == "" {
		operatorType = "ADMIN"
	}
	err := l.svcCtx.DB.WithContext(l.ctx).Transaction(func(tx *gorm.DB) error {
		row, err := lockCouponPoolEntry(tx, tenant, in.EntryId)
		if err != nil {
			return err
		}
		var granted struct {
			Count int64 `gorm:"column:count"`
		}
		if err := tx.Table("coupon_ledger").
			Select("COALESCE(SUM(-delta), 0) AS count").
			Where("tenant_id = ? AND entry_id = ? AND event_type = 'GRANT'", tenant, row.ID).
			Scan(&granted).Error; err != nil {
			return err
		}
		afterRemaining := int64(row.RemainingCount) + int64(in.Delta)
		if afterRemaining < 0 {
			return status.Errorf(codes.InvalidArgument, "库存不足：当前剩余 %d，需要扣减 %d", row.RemainingCount, -in.Delta)
		}
		afterTotal := afterRemaining + granted.Count
		if afterTotal > 2147483647 || afterRemaining > 2147483647 {
			return status.Error(codes.InvalidArgument, "库存超出上限")
		}
		if err := tx.Table("coupon_pool_entries").
			Where("tenant_id = ? AND id = ?", tenant, row.ID).
			Updates(map[string]any{
				"count": afterTotal, "remaining_count": afterRemaining, "updated_at": gorm.Expr("NOW()"),
			}).Error; err != nil {
			return err
		}
		eventType := "ADMIN_ADD"
		if in.Delta < 0 {
			eventType = "ADMIN_SUB"
		}
		return tx.Table("coupon_ledger").Create(map[string]any{
			"entry_id": row.ID, "user_coupon_id": 0, "user_id": 0, "event_type": eventType,
			"delta": in.Delta, "before_count": row.RemainingCount, "after_count": afterRemaining,
			"before_status": couponLedgerStatusNone, "after_status": couponLedgerStatusNone,
			"operator_type": operatorType, "operator_id": in.OperatorId, "order_id": "",
			"remark": in.Remark, "created_at": gorm.Expr("NOW()"), "tenant_id": tenant,
		}).Error
	})
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, status.Error(codes.NotFound, "coupon pool entry not found")
		}
		return nil, err
	}
	return NewGetCouponPoolEntryLogic(l.ctx, l.svcCtx).GetCouponPoolEntry(&marketing.GetCouponPoolEntryRequest{TenantId: tenant, Id: in.EntryId})
}
