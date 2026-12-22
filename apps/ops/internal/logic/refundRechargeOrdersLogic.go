package logic

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"
	"time"

	"lucky/apps/assets/assets"
	"lucky/apps/ops/internal/svc"
	"lucky/apps/ops/ops"
	"lucky/pkg/utils/tenantctx"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type RefundRechargeOrdersLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewRefundRechargeOrdersLogic(ctx context.Context, svcCtx *svc.ServiceContext) *RefundRechargeOrdersLogic {
	return &RefundRechargeOrdersLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func rechargeRefundRequestID(orderNo string) string {
	const prefix = "rrefund_"
	if len(orderNo) <= 64-len(prefix) {
		return prefix + orderNo
	}
	sum := sha256.Sum256([]byte(orderNo))
	return prefix + hex.EncodeToString(sum[:16])
}

func (l *RefundRechargeOrdersLogic) RefundRechargeOrders(in *ops.RefundRechargeOrdersRequest) (*ops.RefundRechargeOrdersReply, error) {
	tenant := in.TenantId
	if tenant == 0 {
		tenant = authzTenant(l.ctx)
	}
	out := &ops.RefundRechargeOrdersReply{FailedOrderNos: make([]string, 0)}
	assetsCtx := tenantctx.WithTenant(l.ctx, int64(tenant))
	for _, id := range in.Ids {
		var row struct {
			OrderNo   string `gorm:"column:order_no"`
			UserID    int64  `gorm:"column:user_id"`
			AmountFen int64  `gorm:"column:amount_fen"`
			Status    int32  `gorm:"column:status"`
		}
		if err := l.svcCtx.DB.WithContext(l.ctx).Raw(`SELECT order_no, user_id, amount_fen, status
			FROM admin_recharge_orders WHERE tenant_id=? AND id=? LIMIT 1`, tenant, id).Scan(&row).Error; err != nil {
			return nil, status.Error(codes.Internal, err.Error())
		}
		if row.OrderNo == "" {
			out.FailedOrderNos = append(out.FailedOrderNos, "")
			continue
		}
		if row.Status != RechargeOrderStatusCompleted {
			out.FailedOrderNos = append(out.FailedOrderNos, row.OrderNo)
			continue
		}
		if l.svcCtx.AssetsRpc == nil {
			out.FailedOrderNos = append(out.FailedOrderNos, row.OrderNo)
			continue
		}
		holdReqID := fmt.Sprintf("rhold_%d_%d", id, time.Now().UnixNano())
		if _, err := l.svcCtx.AssetsRpc.Hold(assetsCtx, &assets.HoldRequest{
			RequestId: holdReqID, UserId: row.UserID, WalletKind: assets.WalletKind_WALLET_KIND_CASH,
			AmountFen: row.AmountFen, BizType: "recharge_refund", BizId: row.OrderNo,
		}); err != nil {
			_ = l.svcCtx.DB.WithContext(l.ctx).Exec(`UPDATE admin_recharge_orders
				SET status=?, error_message=? WHERE tenant_id=? AND id=?`,
				RechargeOrderStatusRefundFailed, truncate("wallet clawback failed: "+err.Error(), 255), tenant, id).Error
			out.FailedOrderNos = append(out.FailedOrderNos, row.OrderNo)
			continue
		}
		refundReqID := rechargeRefundRequestID(row.OrderNo)
		refundResp, err := l.svcCtx.AssetsRpc.Refund(assetsCtx, &assets.RefundRequest{
			RequestId: refundReqID, PaymentId: row.OrderNo, AmountFen: row.AmountFen,
			Reason: "admin recharge refund",
		})
		if err != nil {
			_, _ = l.svcCtx.AssetsRpc.ReleaseHold(assetsCtx, &assets.ReleaseHoldRequest{
				RequestId: holdReqID, Reason: "provider refund failed",
			})
			_ = l.svcCtx.DB.WithContext(l.ctx).Exec(`UPDATE admin_recharge_orders
				SET status=?, error_message=? WHERE tenant_id=? AND id=?`,
				RechargeOrderStatusRefundFailed, truncate(err.Error(), 255), tenant, id).Error
			out.FailedOrderNos = append(out.FailedOrderNos, row.OrderNo)
			continue
		}
		captureID := ""
		if refundResp != nil && refundResp.Refund != nil {
			captureID = refundResp.Refund.ProviderRefundId
		}
		if _, err := l.svcCtx.AssetsRpc.CaptureHold(assetsCtx, &assets.CaptureHoldRequest{
			RequestId: holdReqID, PaymentId: captureID,
		}); err != nil {
			_ = l.svcCtx.DB.WithContext(l.ctx).Exec(`UPDATE admin_recharge_orders
				SET status=?, error_message=? WHERE tenant_id=? AND id=?`,
				RechargeOrderStatusRefundException, truncate("wallet clawback failed: "+err.Error(), 255), tenant, id).Error
			out.FailedOrderNos = append(out.FailedOrderNos, row.OrderNo)
			continue
		}
		update := l.svcCtx.DB.WithContext(l.ctx).Exec(`UPDATE admin_recharge_orders
			SET status=?, refund_amount_fen=?, refunded_at=NOW(), refund_order_no=?, error_message=''
			WHERE tenant_id=? AND id=? AND status=?`,
			RechargeOrderStatusRefunded, row.AmountFen, refundReqID, tenant, id, RechargeOrderStatusCompleted)
		if update.Error != nil {
			return nil, status.Error(codes.Internal, update.Error.Error())
		}
		if update.RowsAffected == 0 {
			out.FailedOrderNos = append(out.FailedOrderNos, row.OrderNo)
			continue
		}
		out.Refunded++
	}
	return out, nil
}

func truncate(value string, limit int) string {
	value = strings.TrimSpace(value)
	if len(value) <= limit {
		return value
	}
	return value[:limit]
}
