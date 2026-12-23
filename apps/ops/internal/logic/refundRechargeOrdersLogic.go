package logic

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"strings"
	"time"

	"lucky/apps/ops/internal/svc"
	"lucky/apps/ops/ops"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"gorm.io/gorm"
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

func loadRechargeBusinessType(ctx context.Context, db *gorm.DB, tenant uint64, orderNo, fallback string) string {
	var value string
	_ = db.WithContext(ctx).Raw(`SELECT CASE WHEN JSON_VALID(metadata_json)
		THEN COALESCE(JSON_UNQUOTE(JSON_EXTRACT(metadata_json, '$.biz')), '') ELSE '' END
		FROM gacha_assets.payment_orders WHERE tenant_id=? AND request_id=? LIMIT 1`,
		tenant, orderNo).Scan(&value).Error
	value = strings.TrimSpace(value)
	if value == "" {
		value = strings.TrimSpace(fallback)
	}
	if value == "" {
		value = "recharge"
	}
	return value
}

// claimAdminRefundOrder creates or reopens the admin refund task for a direct
// recharge refund so the refund-orders page and reconciliation see it.
func (l *RefundRechargeOrdersLogic) claimAdminRefundOrder(tenant, rechargeID uint64, orderNo string, userID uint64,
	amountFen int64, businessType, remark string) (*refundOrderRow, error) {
	now := time.Now().UTC()
	var row *refundOrderRow
	err := l.svcCtx.DB.WithContext(l.ctx).Transaction(func(tx *gorm.DB) error {
		var existing refundOrderRow
		res := tx.Raw(`SELECT `+refundOrderCoreColumns+`
			FROM admin_refund_orders WHERE tenant_id=? AND order_no=? LIMIT 1 FOR UPDATE`,
			tenant, orderNo).Scan(&existing)
		if res.Error != nil {
			return res.Error
		}
		if existing.ID != 0 {
			switch existing.Status {
			case RefundOrderStatusSuccess:
				return status.Error(codes.FailedPrecondition, "refund order already succeeded")
			case RefundOrderStatusApproved:
				return status.Error(codes.FailedPrecondition, "refund order is processing")
			}
			attempt := existing.AttemptNo
			if attempt <= 0 {
				attempt = 1
			}
			if existing.WalletState == RefundWalletReverted {
				attempt++
			}
			if err := tx.Exec(`UPDATE admin_refund_orders
				SET business_type=?, source=?, user_id=?, amount_fen=?, status=?, auditor='admin',
					audit_remark=?, error_message='', auto_approve_at=NULL, attempt_no=?, updated_at=?
				WHERE tenant_id=? AND id=?`,
				businessType, RefundSourceAdmin, userID, amountFen, RefundOrderStatusApproved,
				remark, attempt, now, tenant, existing.ID).Error; err != nil {
				return err
			}
			existing.BusinessType = businessType
			existing.Source = RefundSourceAdmin
			existing.UserID = userID
			existing.AmountFen = amountFen
			existing.Status = RefundOrderStatusApproved
			existing.Auditor = "admin"
			existing.AuditRemark = remark
			existing.AutoApproveAt = nil
			existing.AttemptNo = int32(attempt)
			row = &existing
		} else {
			if err := tx.Exec(`INSERT INTO admin_refund_orders
				(tenant_id, order_no, business_type, user_id, amount_fen, status, created_at, updated_at,
				 apply_reason, audit_remark, auditor, source, auto_approved, wallet_clawback, wallet_state, attempt_no)
				VALUES (?, ?, ?, ?, ?, ?, NOW(), NOW(), '', ?, 'admin', 'admin', 0, 0, 0, 1)`,
				tenant, orderNo, businessType, userID, amountFen, RefundOrderStatusApproved, remark).Error; err != nil {
				return err
			}
			var id uint64
			if err := tx.Raw(`SELECT id FROM admin_refund_orders
				WHERE tenant_id=? AND order_no=? LIMIT 1`, tenant, orderNo).Scan(&id).Error; err != nil {
				return err
			}
			row = &refundOrderRow{
				ID: id, OrderNo: orderNo, BusinessType: businessType, UserID: userID,
				AmountFen: amountFen, Status: RefundOrderStatusApproved, CreatedAt: now,
				Auditor: "admin", AuditRemark: remark, Source: RefundSourceAdmin,
				AttemptNo: 1, WalletState: RefundWalletNone, WalletClawback: 0,
			}
		}
		return syncStoredRefundRow(l.ctx, tx, tenant, orderNo, userID, amountFen, 2, remark, nil, nil)
	})
	if err != nil {
		return nil, err
	}
	_ = rechargeID
	return row, nil
}

func (l *RefundRechargeOrdersLogic) RefundRechargeOrders(in *ops.RefundRechargeOrdersRequest) (*ops.RefundRechargeOrdersReply, error) {
	tenant := in.TenantId
	if tenant == 0 {
		tenant = authzTenant(l.ctx)
	}
	out := &ops.RefundRechargeOrdersReply{FailedOrderNos: make([]string, 0)}
	for _, id := range in.Ids {
		var row struct {
			OrderNo      string `gorm:"column:order_no"`
			UserID       int64  `gorm:"column:user_id"`
			AmountFen    int64  `gorm:"column:amount_fen"`
			Status       int32  `gorm:"column:status"`
			RechargeType string `gorm:"column:recharge_type"`
		}
		if err := l.svcCtx.DB.WithContext(l.ctx).Raw(`SELECT order_no, user_id, amount_fen, status, recharge_type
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
		businessType := loadRechargeBusinessType(l.ctx, l.svcCtx.DB, tenant, row.OrderNo, row.RechargeType)
		remark := "后台充值退款"
		refundRow, claimErr := l.claimAdminRefundOrder(tenant, id, row.OrderNo, uint64(row.UserID),
			row.AmountFen, businessType, remark)
		if claimErr != nil {
			_ = l.svcCtx.DB.WithContext(l.ctx).Exec(`UPDATE admin_recharge_orders
				SET status=?, error_message=? WHERE tenant_id=? AND id=?`,
				RechargeOrderStatusRefundFailed, truncate(claimErr.Error(), 255), tenant, id).Error
			out.FailedOrderNos = append(out.FailedOrderNos, row.OrderNo)
			continue
		}
		providerRefundID, walletState, execErr := executeRefundOrder(l.ctx, l.svcCtx, tenant, refundRow, remark)
		if execErr != nil {
			_ = failRefundOrder(l.ctx, l.svcCtx, tenant, refundRow, walletState, remark, execErr)
			rechargeStatus := int32(RechargeOrderStatusRefundFailed)
			if walletState == RefundWalletDebited {
				rechargeStatus = RechargeOrderStatusRefundException
			}
			_ = l.svcCtx.DB.WithContext(l.ctx).Exec(`UPDATE admin_recharge_orders
				SET status=?, error_message=? WHERE tenant_id=? AND id=?`,
				rechargeStatus, truncate(execErr.Error(), 255), tenant, id).Error
			out.FailedOrderNos = append(out.FailedOrderNos, row.OrderNo)
			continue
		}
		if err := completeRefundOrder(l.ctx, l.svcCtx, tenant, refundRow, providerRefundID, remark); err != nil {
			return nil, status.Error(codes.Internal, err.Error())
		}
		refundReqID := rechargeRefundRequestID(row.OrderNo)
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
