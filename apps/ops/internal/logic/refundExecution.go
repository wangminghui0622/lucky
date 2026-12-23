package logic

import (
	"context"
	"fmt"
	"strings"
	"time"

	"lucky/apps/assets/assets"
	"lucky/apps/ops/internal/svc"
	"lucky/pkg/utils/tenantctx"

	"github.com/zeromicro/go-zero/core/logx"
	"gorm.io/gorm"
)

const refundOrderCoreColumns = `id, order_no, COALESCE(business_type,'') AS business_type, user_id, amount_fen, status,
	created_at, completed_at, third_party_order_id, refund_merchant_id, auditor, finance_auditor,
	audit_remark, COALESCE(apply_reason,'') AS apply_reason, error_message,
	COALESCE(source,'') AS source, auto_approved, auto_approved_at, auto_approve_at,
	COALESCE(auto_mode,'') AS auto_mode, wallet_state, wallet_clawback, attempt_no`

func loadRefundOrderCoreTx(tx *gorm.DB, ctx context.Context, tenant, id uint64) (*refundOrderRow, error) {
	var row refundOrderRow
	if err := tx.WithContext(ctx).Raw(`SELECT `+refundOrderCoreColumns+`
		FROM admin_refund_orders WHERE tenant_id=? AND id=? FOR UPDATE`, tenant, id).Scan(&row).Error; err != nil {
		return nil, err
	}
	if row.ID == 0 {
		return nil, gorm.ErrRecordNotFound
	}
	return &row, nil
}

// executeRefundOrder claws back the credited wallet balance with an idempotent
// hold id, refunds the original external payment, then captures the hold.
// Wallet state is persisted so a retry never debits the wallet twice.
func executeRefundOrder(ctx context.Context, svcCtx *svc.ServiceContext, tenant uint64, row *refundOrderRow, remark string) (string, int32, error) {
	if row == nil || row.AmountFen <= 0 || row.OrderNo == "" {
		return "", RefundWalletNone, fmt.Errorf("invalid refund order")
	}
	if svcCtx.AssetsRpc == nil {
		return "", row.WalletState, fmt.Errorf("assets rpc not configured")
	}
	attempt := row.AttemptNo
	if attempt <= 0 {
		attempt = 1
	}
	holdID := fmt.Sprintf("rhold_%d_%d", row.ID, attempt)
	assetsCtx := tenantctx.WithTenant(ctx, int64(tenant))
	if _, err := svcCtx.AssetsRpc.Hold(assetsCtx, &assets.HoldRequest{
		RequestId: holdID, UserId: int64(row.UserID), WalletKind: assets.WalletKind_WALLET_KIND_CASH,
		AmountFen: row.AmountFen, BizType: "recharge_refund", BizId: row.OrderNo,
	}); err != nil {
		return "", row.WalletState, fmt.Errorf("wallet clawback failed: %w", err)
	}
	if err := svcCtx.DB.WithContext(ctx).Exec(`UPDATE admin_refund_orders
		SET wallet_clawback=1, wallet_state=?, attempt_no=?, updated_at=NOW()
		WHERE tenant_id=? AND id=?`, RefundWalletDebited, attempt, tenant, row.ID).Error; err != nil {
		_, _ = svcCtx.AssetsRpc.ReleaseHold(assetsCtx, &assets.ReleaseHoldRequest{
			RequestId: holdID, Reason: "persist wallet state failed",
		})
		return "", row.WalletState, err
	}
	row.WalletClawback = 1
	row.WalletState = RefundWalletDebited
	row.AttemptNo = attempt

	refundReqID := rechargeRefundRequestID(row.OrderNo)
	refundResp, refundErr := svcCtx.AssetsRpc.Refund(assetsCtx, &assets.RefundRequest{
		RequestId: refundReqID, PaymentId: row.OrderNo, AmountFen: row.AmountFen,
		Reason: "admin after-sale refund " + strings.TrimSpace(remark),
	})
	if refundErr != nil {
		walletState := RefundWalletDebited
		if _, releaseErr := svcCtx.AssetsRpc.ReleaseHold(assetsCtx, &assets.ReleaseHoldRequest{
			RequestId: holdID, Reason: "provider refund failed",
		}); releaseErr == nil {
			walletState = RefundWalletReverted
			_ = svcCtx.DB.WithContext(ctx).Exec(`UPDATE admin_refund_orders
				SET wallet_state=?, updated_at=NOW() WHERE tenant_id=? AND id=?`,
				walletState, tenant, row.ID).Error
		}
		return "", walletState, refundErr
	}
	providerRefundID := ""
	if refundResp != nil && refundResp.Refund != nil {
		providerRefundID = refundResp.Refund.ProviderRefundId
	}
	if providerRefundID == "" {
		providerRefundID = refundReqID
	}
	if _, captureErr := svcCtx.AssetsRpc.CaptureHold(assetsCtx, &assets.CaptureHoldRequest{
		RequestId: holdID, PaymentId: providerRefundID,
	}); captureErr != nil {
		return providerRefundID, RefundWalletDebited, fmt.Errorf("wallet capture failed: %w", captureErr)
	}
	return providerRefundID, RefundWalletDebited, nil
}

func completeRefundOrder(ctx context.Context, svcCtx *svc.ServiceContext, tenant uint64, row *refundOrderRow,
	providerRefundID, remark string) error {
	now := time.Now().UTC()
	if err := svcCtx.DB.WithContext(ctx).Exec(`UPDATE admin_refund_orders
		SET status=?, third_party_order_id=?, error_message='', audit_remark=?,
			wallet_clawback=1, wallet_state=?, completed_at=?, updated_at=?
		WHERE tenant_id=? AND id=?`,
		RefundOrderStatusSuccess, providerRefundID, remark, RefundWalletDebited, now, now, tenant, row.ID).Error; err != nil {
		return err
	}
	if err := syncStoredRefundRow(ctx, svcCtx.DB, tenant, row.OrderNo, row.UserID,
		row.AmountFen, 3, remark, nil, &now); err != nil {
		logx.WithContext(ctx).Errorf("sync stored refund success tenant=%d order=%s: %v", tenant, row.OrderNo, err)
	}
	return nil
}

func failRefundOrder(ctx context.Context, svcCtx *svc.ServiceContext, tenant uint64, row *refundOrderRow,
	walletState int32, remark string, execErr error) error {
	now := time.Now().UTC()
	message := ""
	if execErr != nil {
		message = truncate(execErr.Error(), 255)
	}
	if err := svcCtx.DB.WithContext(ctx).Exec(`UPDATE admin_refund_orders
		SET status=?, error_message=?, audit_remark=?, wallet_state=?, updated_at=?
		WHERE tenant_id=? AND id=?`,
		RefundOrderStatusException, message, remark, walletState, now, tenant, row.ID).Error; err != nil {
		return err
	}
	displayRemark := strings.TrimSpace(remark)
	if message != "" {
		if displayRemark != "" {
			displayRemark += "：" + message
		} else {
			displayRemark = message
		}
	}
	if err := syncStoredRefundRow(ctx, svcCtx.DB, tenant, row.OrderNo, row.UserID,
		row.AmountFen, 2, displayRemark, nil, nil); err != nil {
		logx.WithContext(ctx).Errorf("sync stored refund exception tenant=%d order=%s: %v", tenant, row.OrderNo, err)
	}
	return nil
}
