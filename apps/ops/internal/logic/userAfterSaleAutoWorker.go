package logic

import (
	"context"
	"time"

	"lucky/apps/ops/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
	"gorm.io/gorm"
)

const userAfterSaleAutoInterval = 2 * time.Second

func StartUserAfterSaleAutoWorker(ctx context.Context, svcCtx *svc.ServiceContext) {
	if svcCtx == nil || svcCtx.DB == nil || svcCtx.AssetsRpc == nil {
		return
	}
	go func() {
		ticker := time.NewTicker(userAfterSaleAutoInterval)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				workCtx, cancel := context.WithTimeout(ctx, 2*time.Minute)
				if err := ProcessDueUserAfterSales(workCtx, svcCtx, 0); err != nil {
					logx.WithContext(workCtx).Errorf("auto approve user after-sale: %v", err)
				}
				cancel()
			}
		}
	}()
}

// ProcessDueUserAfterSales executes pending user after-sale requests whose
// scheduled auto-approval time is due. tenant=0 scans all tenants.
func ProcessDueUserAfterSales(ctx context.Context, svcCtx *svc.ServiceContext, tenant uint64) error {
	if svcCtx == nil || svcCtx.DB == nil || svcCtx.AssetsRpc == nil {
		return nil
	}
	query := `SELECT id, tenant_id FROM admin_refund_orders
		WHERE source='user' AND status=? AND auto_approve_at IS NOT NULL AND auto_approve_at<=?`
	args := []any{RefundOrderStatusPending, time.Now().UTC()}
	if tenant != 0 {
		query += ` AND tenant_id=?`
		args = append(args, tenant)
	}
	query += ` ORDER BY auto_approve_at ASC, id ASC LIMIT 10`
	rows, err := svcCtx.DB.WithContext(ctx).Raw(query, args...).Rows()
	if err != nil {
		return err
	}
	type dueRow struct {
		ID       uint64
		TenantID uint64
	}
	due := make([]dueRow, 0, 10)
	for rows.Next() {
		var item dueRow
		if err := rows.Scan(&item.ID, &item.TenantID); err != nil {
			_ = rows.Close()
			return err
		}
		due = append(due, item)
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		return err
	}
	_ = rows.Close()
	var firstErr error
	for _, item := range due {
		if err := autoApproveRefundOrder(ctx, svcCtx, item.TenantID, item.ID); err != nil && firstErr == nil {
			firstErr = err
		}
	}
	return firstErr
}

func autoApproveRefundOrder(ctx context.Context, svcCtx *svc.ServiceContext, tenant, id uint64) error {
	now := time.Now().UTC()
	var row *refundOrderRow
	var mode string
	err := svcCtx.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		loaded, err := loadRefundOrderCoreTx(tx, ctx, tenant, id)
		if err != nil {
			if err == gorm.ErrRecordNotFound {
				return nil
			}
			return err
		}
		row = loaded
		if normalizeRefundSource(row.Source) != RefundSourceUser || row.Status != RefundOrderStatusPending ||
			row.AutoApproveAt == nil || row.AutoApproveAt.After(now) {
			return nil
		}
		reservedMode, reserved, err := reserveAutoRefundBudget(ctx, tx, tenant, row.AmountFen)
		if err != nil {
			return err
		}
		if !reserved {
			message := "自动退款额度不足，已转人工处理"
			if err := tx.Exec(`UPDATE admin_refund_orders
				SET auto_approve_at=NULL, audit_remark=?, updated_at=?
				WHERE tenant_id=? AND id=? AND status=?`,
				message, now, tenant, id, RefundOrderStatusPending).Error; err != nil {
				return err
			}
			row.AutoApproveAt = nil
			row.AuditRemark = message
			if err := syncStoredRefundRow(ctx, tx, tenant, row.OrderNo, row.UserID,
				row.AmountFen, 1, message, nil, nil); err != nil {
				return err
			}
			return nil
		}
		mode = reservedMode
		attempt := row.AttemptNo
		if attempt <= 0 {
			attempt = 1
		}
		if row.WalletState == RefundWalletReverted {
			attempt++
		}
		remark := "系统自动审核通过"
		if err := tx.Exec(`UPDATE admin_refund_orders
			SET status=?, auto_approved=1, auto_approved_at=?, auto_approve_at=NULL, auto_mode=?,
				auditor='system', audit_remark=?, error_message='', attempt_no=?, updated_at=?
			WHERE tenant_id=? AND id=? AND status=?`,
			RefundOrderStatusApproved, now, mode, remark, attempt, now,
			tenant, id, RefundOrderStatusPending).Error; err != nil {
			return err
		}
		row.Status = RefundOrderStatusApproved
		row.AutoApproved = 1
		row.AutoApprovedAt = &now
		row.AutoApproveAt = nil
		row.AutoMode = mode
		row.Auditor = "system"
		row.AuditRemark = remark
		row.AttemptNo = int32(attempt)
		return syncStoredRefundRow(ctx, tx, tenant, row.OrderNo, row.UserID,
			row.AmountFen, 2, remark, nil, nil)
	})
	if err != nil {
		return err
	}
	if row == nil || row.Status != RefundOrderStatusApproved {
		return nil
	}
	remark := row.AuditRemark
	providerRefundID, walletState, execErr := executeRefundOrder(ctx, svcCtx, tenant, row, remark)
	if execErr != nil {
		if failErr := failRefundOrder(ctx, svcCtx, tenant, row, walletState, remark, execErr); failErr != nil {
			logx.WithContext(ctx).Errorf("mark auto refund failed tenant=%d id=%d: %v", tenant, id, failErr)
		}
		if walletState != RefundWalletDebited {
			restoreAutoRefundBudget(ctx, svcCtx.DB, tenant, mode, row.AmountFen)
		}
		return execErr
	}
	if err := completeRefundOrder(ctx, svcCtx, tenant, row, providerRefundID, remark); err != nil {
		return err
	}
	return nil
}
