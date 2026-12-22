package logic

import (
	"context"
	"errors"

	"lucky/apps/ops/internal/svc"
	"lucky/apps/ops/ops"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"gorm.io/gorm"
)

type ReceiveUserShipmentOrderLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewReceiveUserShipmentOrderLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ReceiveUserShipmentOrderLogic {
	return &ReceiveUserShipmentOrderLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

// ReceiveUserShipmentOrder：待收货(4) -> 已完成/已签收(5)，重复签收幂等。
func (l *ReceiveUserShipmentOrderLogic) ReceiveUserShipmentOrder(in *ops.ReceiveUserShipmentOrderRequest) (*ops.ShipmentOrder, error) {
	order, err := loadUserShipmentOrder(l.ctx, l.svcCtx, in.TenantId, in.UserId, in.OrderNo)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, status.Error(codes.NotFound, "shipment order not found")
	}
	if err != nil {
		return nil, err
	}
	switch order.Status {
	case ShipmentOrderStatusCompleted:
		return order, nil
	case ShipmentOrderStatusPendingReceipt:
	case ShipmentOrderStatusClosed, ShipmentOrderStatusUserClosed:
		return nil, status.Error(codes.FailedPrecondition, "shipment order is closed")
	default:
		return nil, status.Error(codes.FailedPrecondition, "shipment order has not been shipped")
	}
	res := l.svcCtx.DB.WithContext(l.ctx).Exec(`UPDATE admin_shipment_orders
		SET status=?, completed_at=NOW(), updated_at=NOW()
		WHERE tenant_id=? AND user_id=? AND order_no=? AND status=?`,
		ShipmentOrderStatusCompleted, in.TenantId, in.UserId, in.OrderNo, ShipmentOrderStatusPendingReceipt)
	if res.Error != nil {
		return nil, res.Error
	}
	if res.RowsAffected == 0 {
		latest, loadErr := loadUserShipmentOrder(l.ctx, l.svcCtx, in.TenantId, in.UserId, in.OrderNo)
		if loadErr != nil {
			return nil, loadErr
		}
		if latest.Status == ShipmentOrderStatusCompleted {
			return latest, nil
		}
		return nil, status.Error(codes.Aborted, "shipment order status changed, retry")
	}
	return loadUserShipmentOrder(l.ctx, l.svcCtx, in.TenantId, in.UserId, in.OrderNo)
}
