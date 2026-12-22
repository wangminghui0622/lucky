package logic

import (
	"context"
	"fmt"
	"time"

	"lucky/apps/assets/assets"
	"lucky/apps/ops/internal/svc"
	"lucky/apps/ops/ops"
	"lucky/pkg/utils/tenantctx"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type OperateRefundOrderLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewOperateRefundOrderLogic(ctx context.Context, svcCtx *svc.ServiceContext) *OperateRefundOrderLogic {
	return &OperateRefundOrderLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func (l *OperateRefundOrderLogic) loadRefundRow(tenant, id uint64) (*refundOrderRow, error) {
	var row refundOrderRow
	if err := l.svcCtx.DB.WithContext(l.ctx).Raw(`SELECT r.id, r.order_no, r.user_id, COALESCE(u.nickname,'') AS nickname,
		r.real_name, r.alipay_account, r.amount_fen, r.status, r.created_at, r.completed_at,
		r.third_party_order_id, r.refund_merchant_id, r.auditor, r.finance_auditor, r.audit_remark, r.error_message
		FROM admin_refund_orders r
		LEFT JOIN gacha_identity.user_users u ON u.tenant_id=r.tenant_id AND u.id=r.user_id
		WHERE r.tenant_id=? AND r.id=?`, tenant, id).Scan(&row).Error; err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	if row.ID == 0 {
		return nil, status.Error(codes.NotFound, "refund order not found")
	}
	return &row, nil
}

func (l *OperateRefundOrderLogic) executeRefund(tenant uint64, row *refundOrderRow, remark string) (providerRefundID string, err error) {
	if row.AmountFen <= 0 || row.OrderNo == "" {
		return "", fmt.Errorf("invalid refund order")
	}
	if l.svcCtx.AssetsRpc == nil {
		return "", fmt.Errorf("assets rpc not configured")
	}
	assetsCtx := tenantctx.WithTenant(l.ctx, int64(tenant))
	holdID := fmt.Sprintf("rhold_%d_%d", row.ID, time.Now().UnixNano())
	if _, err := l.svcCtx.AssetsRpc.Hold(assetsCtx, &assets.HoldRequest{
		RequestId: holdID, UserId: int64(row.UserID), WalletKind: assets.WalletKind_WALLET_KIND_CASH,
		AmountFen: row.AmountFen, BizType: "after_sale_refund", BizId: row.OrderNo,
	}); err != nil {
		return "", fmt.Errorf("wallet clawback failed: %w", err)
	}
	refundReqID := rechargeRefundRequestID(row.OrderNo)
	refundResp, refundErr := l.svcCtx.AssetsRpc.Refund(assetsCtx, &assets.RefundRequest{
		RequestId: refundReqID, PaymentId: row.OrderNo, AmountFen: row.AmountFen,
		Reason: "admin after-sale refund " + remark,
	})
	if refundErr != nil {
		_, _ = l.svcCtx.AssetsRpc.ReleaseHold(assetsCtx, &assets.ReleaseHoldRequest{
			RequestId: holdID, Reason: "provider refund failed",
		})
		return "", refundErr
	}
	if refundResp != nil && refundResp.Refund != nil {
		providerRefundID = refundResp.Refund.ProviderRefundId
	}
	if providerRefundID == "" {
		providerRefundID = refundReqID
	}
	if _, captureErr := l.svcCtx.AssetsRpc.CaptureHold(assetsCtx, &assets.CaptureHoldRequest{
		RequestId: holdID, PaymentId: providerRefundID,
	}); captureErr != nil {
		return providerRefundID, fmt.Errorf("wallet capture failed: %w", captureErr)
	}
	return providerRefundID, nil
}

func (l *OperateRefundOrderLogic) OperateRefundOrder(in *ops.OperateRefundOrderRequest) (*ops.RefundOrder, error) {
	tenant := in.TenantId
	if tenant == 0 {
		tenant = authzTenant(l.ctx)
	}
	row, err := l.loadRefundRow(tenant, in.Id)
	if err != nil {
		return nil, err
	}
	switch in.Action {
	case 1, 2, 4:
		if row.Status == RefundOrderStatusSuccess {
			return row.toProto(), nil
		}
		if row.Status == RefundOrderStatusRejected || row.Status == RefundOrderStatusManual {
			return nil, status.Error(codes.FailedPrecondition, "refund order is already closed")
		}
		providerRefundID, execErr := l.executeRefund(tenant, row, in.Remark)
		if execErr != nil {
			_ = l.svcCtx.DB.WithContext(l.ctx).Exec(`UPDATE admin_refund_orders
				SET status=?, auditor='admin', audit_remark=?, error_message=? WHERE tenant_id=? AND id=?`,
				RefundOrderStatusException, in.Remark, truncate(execErr.Error(), 255), tenant, in.Id).Error
		} else {
			_ = l.svcCtx.DB.WithContext(l.ctx).Exec(`UPDATE admin_refund_orders
				SET status=?, auditor='admin', audit_remark=?, third_party_order_id=?, error_message='', completed_at=NOW()
				WHERE tenant_id=? AND id=?`,
				RefundOrderStatusSuccess, in.Remark, providerRefundID, tenant, in.Id).Error
		}
	case 3:
		if err := l.svcCtx.DB.WithContext(l.ctx).Exec(`UPDATE admin_refund_orders
			SET status=?, auditor='admin', audit_remark=?, completed_at=NOW() WHERE tenant_id=? AND id=?`,
			RefundOrderStatusManual, in.Remark, tenant, in.Id).Error; err != nil {
			return nil, status.Error(codes.Internal, err.Error())
		}
	case 5:
		if err := l.svcCtx.DB.WithContext(l.ctx).Exec(`UPDATE admin_refund_orders
			SET status=?, auditor='admin', audit_remark=?, completed_at=NOW() WHERE tenant_id=? AND id=?`,
			RefundOrderStatusRejected, in.Remark, tenant, in.Id).Error; err != nil {
			return nil, status.Error(codes.Internal, err.Error())
		}
	default:
		return nil, status.Error(codes.InvalidArgument, "unsupported action")
	}
	updated, err := l.loadRefundRow(tenant, in.Id)
	if err != nil {
		return nil, err
	}
	return updated.toProto(), nil
}
