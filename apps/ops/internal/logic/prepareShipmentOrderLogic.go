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

type PrepareShipmentOrderLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewPrepareShipmentOrderLogic(ctx context.Context, svcCtx *svc.ServiceContext) *PrepareShipmentOrderLogic {
	return &PrepareShipmentOrderLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// PrepareShipmentOrder：待备货(3) -> 备货中(8)，备货中重复调用幂等。
func (l *PrepareShipmentOrderLogic) PrepareShipmentOrder(in *ops.PrepareShipmentOrderRequest) (*ops.ShipmentOrder, error) {
	tenant := in.TenantId
	if tenant == 0 {
		tenant = authzTenant(l.ctx)
	}
	order, err := loadShipmentOrder(l.ctx, l.svcCtx, tenant, in.Id)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, status.Error(codes.NotFound, "shipment order not found")
	}
	if err != nil {
		return nil, err
	}
	switch order.Status {
	case ShipmentOrderStatusPreparing:
		return order, nil
	case ShipmentOrderStatusPendingShipment:
	case ShipmentOrderStatusPendingReceipt:
		return nil, status.Error(codes.FailedPrecondition, "shipment already shipped")
	case ShipmentOrderStatusCompleted:
		return nil, status.Error(codes.FailedPrecondition, "shipment already completed")
	case ShipmentOrderStatusClosed, ShipmentOrderStatusUserClosed:
		return nil, status.Error(codes.FailedPrecondition, "shipment order is closed")
	default:
		return nil, status.Error(codes.FailedPrecondition, "shipment order cannot be prepared in current status")
	}
	res := l.svcCtx.DB.WithContext(l.ctx).Exec(`UPDATE admin_shipment_orders
		SET status=?, updated_at=NOW() WHERE tenant_id=? AND id=? AND status=?`,
		ShipmentOrderStatusPreparing, tenant, in.Id, ShipmentOrderStatusPendingShipment)
	if res.Error != nil {
		return nil, res.Error
	}
	if res.RowsAffected == 0 {
		latest, loadErr := loadShipmentOrder(l.ctx, l.svcCtx, tenant, in.Id)
		if errors.Is(loadErr, gorm.ErrRecordNotFound) {
			return nil, status.Error(codes.NotFound, "shipment order not found")
		}
		if loadErr != nil {
			return nil, loadErr
		}
		if latest.Status == ShipmentOrderStatusPreparing {
			return latest, nil
		}
		return nil, status.Error(codes.Aborted, "shipment order status changed, retry")
	}
	return loadShipmentOrder(l.ctx, l.svcCtx, tenant, in.Id)
}
