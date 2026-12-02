package logic

import (
	"context"
	"errors"
	"time"

	"lucky/apps/ops/internal/svc"
	"lucky/apps/ops/ops"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"gorm.io/gorm"
)

type UpdateShipmentOrderLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewUpdateShipmentOrderLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdateShipmentOrderLogic {
	return &UpdateShipmentOrderLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func (l *UpdateShipmentOrderLogic) UpdateShipmentOrder(in *ops.UpdateShipmentOrderRequest) (*ops.ShipmentOrder, error) {
	tenant := in.TenantId
	if tenant == 0 {
		tenant = authzTenant(l.ctx)
	}
	var shippedAt, completedAt *time.Time
	if in.ShippedAtUnixMillis > 0 {
		value := time.UnixMilli(in.ShippedAtUnixMillis)
		shippedAt = &value
	}
	if in.CompletedAtUnixMillis > 0 {
		value := time.UnixMilli(in.CompletedAtUnixMillis)
		completedAt = &value
	}
	res := l.svcCtx.DB.WithContext(l.ctx).Exec(`UPDATE admin_shipment_orders SET status=?, remark=?,
		receiver_name=?, receiver_phone=?, receiver_address=?, logistics_company=?, tracking_no=?,
		shipped_at=?, completed_at=?, updated_at=NOW()
		WHERE tenant_id=? AND id=?`,
		in.Status, in.Remark, in.ReceiverName, in.ReceiverPhone, in.ReceiverAddress,
		in.LogisticsCompany, in.TrackingNo, shippedAt, completedAt, tenant, in.Id)
	if res.Error != nil {
		return nil, res.Error
	}
	if res.RowsAffected == 0 {
		return nil, status.Error(codes.NotFound, "shipment order not found")
	}
	order, err := loadShipmentOrder(l.ctx, l.svcCtx, tenant, in.Id)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, status.Error(codes.NotFound, "shipment order not found")
	}
	return order, err
}
