package logic

import (
	"context"

	"lucky/apps/ops/internal/svc"
	"lucky/apps/ops/ops"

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

func (l *OperateRefundOrderLogic) OperateRefundOrder(in *ops.OperateRefundOrderRequest) (*ops.RefundOrder, error) {
	tenant := in.TenantId
	if tenant == 0 {
		tenant = authzTenant(l.ctx)
	}
	targetStatus := int32(RefundOrderStatusApproved)
	completed := false
	switch in.Action {
	case 1:
		targetStatus = RefundOrderStatusApproved
	case 2, 4:
		targetStatus = RefundOrderStatusSuccess
		completed = true
	case 3:
		targetStatus = RefundOrderStatusManual
		completed = true
	default:
		return nil, status.Error(codes.InvalidArgument, "unsupported action")
	}
	query := `UPDATE admin_refund_orders SET status=?, auditor='admin', audit_remark=?`
	args := []any{targetStatus, in.Remark}
	if completed {
		query += `, completed_at=NOW()`
	}
	query += ` WHERE tenant_id=? AND id=?`
	args = append(args, tenant, in.Id)
	if err := l.svcCtx.DB.WithContext(l.ctx).Exec(query, args...).Error; err != nil {
		return nil, err
	}
	var row refundOrderRow
	if err := l.svcCtx.DB.WithContext(l.ctx).Raw(`SELECT r.id, r.order_no, r.user_id, COALESCE(u.nickname,'') AS nickname,
		r.real_name, r.alipay_account, r.amount_fen, r.status, r.created_at, r.completed_at,
		r.third_party_order_id, r.refund_merchant_id, r.auditor, r.finance_auditor, r.audit_remark, r.error_message
		FROM admin_refund_orders r
		LEFT JOIN gacha_identity.user_users u ON u.tenant_id=r.tenant_id AND u.id=r.user_id
		WHERE r.tenant_id=? AND r.id=?`, tenant, in.Id).Scan(&row).Error; err != nil {
		return nil, err
	}
	if row.ID == 0 {
		return nil, status.Error(codes.NotFound, "refund order not found")
	}
	return row.toProto(), nil
}
