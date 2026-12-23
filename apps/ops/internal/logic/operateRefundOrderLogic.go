package logic

import (
	"context"
	"time"

	"lucky/apps/ops/internal/svc"
	"lucky/apps/ops/ops"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"gorm.io/gorm"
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
	if err := l.svcCtx.DB.WithContext(l.ctx).Raw(`SELECT r.id, r.order_no, COALESCE(r.business_type,'') AS business_type,
		r.user_id, COALESCE(u.nickname,'') AS nickname, r.real_name, r.alipay_account, r.amount_fen,
		r.status, r.created_at, r.completed_at, r.third_party_order_id, r.refund_merchant_id,
		r.auditor, r.finance_auditor, r.audit_remark, COALESCE(r.apply_reason,'') AS apply_reason,
		r.error_message, COALESCE(NULLIF(r.source,''),'user') AS source, r.auto_approved,
		r.auto_approved_at, r.auto_approve_at, COALESCE(r.auto_mode,'') AS auto_mode,
		r.wallet_state, r.wallet_clawback, r.attempt_no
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

func mapRefundDBError(err error) error {
	if err == nil {
		return nil
	}
	if _, ok := status.FromError(err); ok {
		return err
	}
	if err == gorm.ErrRecordNotFound {
		return status.Error(codes.NotFound, "refund order not found")
	}
	return status.Error(codes.Internal, err.Error())
}

func (l *OperateRefundOrderLogic) rejectRefund(tenant, id uint64, remark string) error {
	return l.svcCtx.DB.WithContext(l.ctx).Transaction(func(tx *gorm.DB) error {
		row, err := loadRefundOrderCoreTx(tx, l.ctx, tenant, id)
		if err != nil {
			return mapRefundDBError(err)
		}
		if row.Status != RefundOrderStatusPending {
			return status.Error(codes.FailedPrecondition, "only pending refund order can be rejected")
		}
		now := time.Now().UTC()
		message := "管理员拒绝退款申请"
		if trimmed := trimNonEmpty(remark); trimmed != "" {
			message += "：" + trimmed
		}
		if err := tx.Exec(`UPDATE admin_refund_orders
			SET status=?, auditor='admin', audit_remark=?, error_message=?, auto_approve_at=NULL,
				auto_mode='', completed_at=?, updated_at=?
			WHERE tenant_id=? AND id=? AND status=?`,
			RefundOrderStatusRejected, remark, truncate(message, 255), now, now, tenant, id, RefundOrderStatusPending).Error; err != nil {
			return err
		}
		return syncStoredRefundRow(l.ctx, tx, tenant, row.OrderNo, row.UserID, row.AmountFen,
			4, remark, nil, nil)
	})
}

func (l *OperateRefundOrderLogic) markRefundManual(tenant, id uint64, remark string) error {
	return l.svcCtx.DB.WithContext(l.ctx).Transaction(func(tx *gorm.DB) error {
		row, err := loadRefundOrderCoreTx(tx, l.ctx, tenant, id)
		if err != nil {
			return mapRefundDBError(err)
		}
		if row.Status == RefundOrderStatusSuccess || row.Status == RefundOrderStatusManual {
			return nil
		}
		if row.Status == RefundOrderStatusRejected {
			return status.Error(codes.FailedPrecondition, "refund order is already closed")
		}
		if row.Status == RefundOrderStatusApproved {
			return status.Error(codes.FailedPrecondition, "refund order is processing")
		}
		now := time.Now().UTC()
		if err := tx.Exec(`UPDATE admin_refund_orders
			SET status=?, auditor='admin', audit_remark=?, auto_approve_at=NULL, completed_at=?, updated_at=?
			WHERE tenant_id=? AND id=?`,
			RefundOrderStatusManual, remark, now, now, tenant, id).Error; err != nil {
			return err
		}
		return syncStoredRefundRow(l.ctx, tx, tenant, row.OrderNo, row.UserID, row.AmountFen,
			2, remark, nil, nil)
	})
}

func (l *OperateRefundOrderLogic) OperateRefundOrder(in *ops.OperateRefundOrderRequest) (*ops.RefundOrder, error) {
	tenant := in.TenantId
	if tenant == 0 {
		tenant = authzTenant(l.ctx)
	}
	if in.Id == 0 {
		return nil, status.Error(codes.InvalidArgument, "refund order id required")
	}
	switch in.Action {
	case 3:
		if err := l.markRefundManual(tenant, in.Id, in.Remark); err != nil {
			return nil, mapRefundDBError(err)
		}
	case 5:
		if err := l.rejectRefund(tenant, in.Id, in.Remark); err != nil {
			return nil, mapRefundDBError(err)
		}
	case 1, 2, 4:
		var row *refundOrderRow
		err := l.svcCtx.DB.WithContext(l.ctx).Transaction(func(tx *gorm.DB) error {
			loaded, err := loadRefundOrderCoreTx(tx, l.ctx, tenant, in.Id)
			if err != nil {
				return mapRefundDBError(err)
			}
			row = loaded
			switch row.Status {
			case RefundOrderStatusSuccess:
				return nil
			case RefundOrderStatusRejected, RefundOrderStatusManual:
				return status.Error(codes.FailedPrecondition, "refund order is already closed")
			case RefundOrderStatusApproved:
				if in.Action != 4 {
					return status.Error(codes.FailedPrecondition, "refund order is processing")
				}
			}
			attempt := row.AttemptNo
			if attempt <= 0 {
				attempt = 1
			}
			if row.WalletState == RefundWalletReverted {
				attempt++
			}
			if err := tx.Exec(`UPDATE admin_refund_orders
				SET status=?, auditor='admin', audit_remark=?, error_message='', auto_approve_at=NULL,
					attempt_no=?, updated_at=NOW()
				WHERE tenant_id=? AND id=?`,
				RefundOrderStatusApproved, in.Remark, attempt, tenant, in.Id).Error; err != nil {
				return err
			}
			row.Status = RefundOrderStatusApproved
			row.Auditor = "admin"
			row.AuditRemark = in.Remark
			row.AutoApproveAt = nil
			row.AttemptNo = int32(attempt)
			return nil
		})
		if err != nil {
			return nil, mapRefundDBError(err)
		}
		if row.Status == RefundOrderStatusApproved {
			providerRefundID, walletState, execErr := executeRefundOrder(l.ctx, l.svcCtx, tenant, row, in.Remark)
			if execErr != nil {
				if err := failRefundOrder(l.ctx, l.svcCtx, tenant, row, walletState, in.Remark, execErr); err != nil {
					return nil, mapRefundDBError(err)
				}
			} else if err := completeRefundOrder(l.ctx, l.svcCtx, tenant, row, providerRefundID, in.Remark); err != nil {
				return nil, mapRefundDBError(err)
			}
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
