package logic

import (
	"context"

	"lucky/apps/ops/internal/svc"
	"lucky/apps/ops/ops"

	"github.com/zeromicro/go-zero/core/logx"
)

type RefundRechargeOrdersLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewRefundRechargeOrdersLogic(ctx context.Context, svcCtx *svc.ServiceContext) *RefundRechargeOrdersLogic {
	return &RefundRechargeOrdersLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func (l *RefundRechargeOrdersLogic) RefundRechargeOrders(in *ops.RefundRechargeOrdersRequest) (*ops.RefundRechargeOrdersReply, error) {
	tenant := in.TenantId
	if tenant == 0 {
		tenant = authzTenant(l.ctx)
	}
	out := &ops.RefundRechargeOrdersReply{FailedOrderNos: make([]string, 0)}
	for _, id := range in.Ids {
		res := l.svcCtx.DB.WithContext(l.ctx).Exec(`UPDATE admin_recharge_orders
			SET status=?, refund_amount_fen=amount_fen, refunded_at=NOW()
			WHERE tenant_id=? AND id=? AND status=?`,
			RechargeOrderStatusRefunded, tenant, id, RechargeOrderStatusCompleted)
		if res.Error != nil {
			return nil, res.Error
		}
		if res.RowsAffected == 0 {
			var orderNo string
			_ = l.svcCtx.DB.WithContext(l.ctx).Raw(`SELECT order_no FROM admin_recharge_orders
				WHERE tenant_id=? AND id=?`, tenant, id).Scan(&orderNo).Error
			out.FailedOrderNos = append(out.FailedOrderNos, orderNo)
			continue
		}
		out.Refunded++
	}
	return out, nil
}
