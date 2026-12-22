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

type CancelUserShipmentOrderLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewCancelUserShipmentOrderLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CancelUserShipmentOrderLogic {
	return &CancelUserShipmentOrderLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

// CancelUserShipmentOrder：仅待备货(3)可取消，取消后状态 7 用户关闭；备货中及之后不允许取消。
func (l *CancelUserShipmentOrderLogic) CancelUserShipmentOrder(in *ops.CancelUserShipmentOrderRequest) (*ops.ShipmentOrder, error) {
	order, err := loadUserShipmentOrder(l.ctx, l.svcCtx, in.TenantId, in.UserId, in.OrderNo)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, status.Error(codes.NotFound, "shipment order not found")
	}
	if err != nil {
		return nil, err
	}
	switch order.Status {
	case ShipmentOrderStatusUserClosed:
		return order, nil
	case ShipmentOrderStatusPendingShipment:
	case ShipmentOrderStatusPreparing:
		return nil, status.Error(codes.FailedPrecondition, "shipment is preparing, cannot cancel")
	case ShipmentOrderStatusPendingReceipt, ShipmentOrderStatusCompleted:
		return nil, status.Error(codes.FailedPrecondition, "shipment already shipped, contact support")
	case ShipmentOrderStatusClosed:
		return nil, status.Error(codes.FailedPrecondition, "shipment order is closed")
	default:
		return nil, status.Error(codes.FailedPrecondition, "shipment order cannot be canceled")
	}
	res := l.svcCtx.DB.WithContext(l.ctx).Exec(`UPDATE admin_shipment_orders
		SET status=?, closed_at=NOW(), closed_by='user', close_reason='用户取消', assets_released=0, updated_at=NOW()
		WHERE tenant_id=? AND user_id=? AND order_no=? AND status=?`,
		ShipmentOrderStatusUserClosed, in.TenantId, in.UserId, order.OrderNo, ShipmentOrderStatusPendingShipment)
	if res.Error != nil {
		return nil, res.Error
	}
	if res.RowsAffected == 0 {
		latest, loadErr := loadUserShipmentOrder(l.ctx, l.svcCtx, in.TenantId, in.UserId, in.OrderNo)
		if loadErr != nil {
			return nil, loadErr
		}
		if latest.Status == ShipmentOrderStatusUserClosed {
			return latest, nil
		}
		return nil, status.Error(codes.Aborted, "shipment order status changed, retry")
	}
	return loadUserShipmentOrder(l.ctx, l.svcCtx, in.TenantId, in.UserId, in.OrderNo)
}
