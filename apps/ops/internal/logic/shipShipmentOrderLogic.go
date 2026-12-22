package logic

import (
	"context"
	"errors"
	"strings"
	"time"
	"unicode/utf8"

	"lucky/apps/ops/internal/svc"
	"lucky/apps/ops/ops"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"gorm.io/gorm"
)

type ShipShipmentOrderLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewShipShipmentOrderLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ShipShipmentOrderLogic {
	return &ShipShipmentOrderLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// ShipShipmentOrder：待备货(3)/备货中(8) -> 待收货(4)，记录物流信息。
func (l *ShipShipmentOrderLogic) ShipShipmentOrder(in *ops.ShipShipmentOrderRequest) (*ops.ShipmentOrder, error) {
	tenant := in.TenantId
	if tenant == 0 {
		tenant = authzTenant(l.ctx)
	}
	company := strings.TrimSpace(in.LogisticsCompany)
	trackingNo := strings.TrimSpace(in.TrackingNo)
	if company == "" || utf8.RuneCountInString(company) > 128 {
		return nil, status.Error(codes.InvalidArgument, "invalid logistics company")
	}
	if trackingNo == "" || utf8.RuneCountInString(trackingNo) > 128 {
		return nil, status.Error(codes.InvalidArgument, "invalid tracking no")
	}
	order, err := loadShipmentOrder(l.ctx, l.svcCtx, tenant, in.Id)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, status.Error(codes.NotFound, "shipment order not found")
	}
	if err != nil {
		return nil, err
	}
	switch order.Status {
	case ShipmentOrderStatusPendingShipment, ShipmentOrderStatusPreparing:
	case ShipmentOrderStatusPendingReceipt:
		return nil, status.Error(codes.FailedPrecondition, "shipment already shipped")
	case ShipmentOrderStatusCompleted:
		return nil, status.Error(codes.FailedPrecondition, "shipment already completed")
	case ShipmentOrderStatusClosed, ShipmentOrderStatusUserClosed:
		return nil, status.Error(codes.FailedPrecondition, "shipment order is closed")
	default:
		return nil, status.Error(codes.FailedPrecondition, "shipment order cannot be shipped in current status")
	}
	shippedAt := time.Now()
	if in.ShippedAtUnixMillis > 0 {
		shippedAt = time.UnixMilli(in.ShippedAtUnixMillis)
	}
	res := l.svcCtx.DB.WithContext(l.ctx).Exec(`UPDATE admin_shipment_orders
		SET status=?, logistics_company=?, tracking_no=?, shipped_at=?, updated_at=NOW()
		WHERE tenant_id=? AND id=? AND status IN (?, ?)`,
		ShipmentOrderStatusPendingReceipt, company, trackingNo, shippedAt,
		tenant, in.Id, ShipmentOrderStatusPendingShipment, ShipmentOrderStatusPreparing)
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
		if latest.Status == ShipmentOrderStatusPendingReceipt {
			return nil, status.Error(codes.FailedPrecondition, "shipment already shipped")
		}
		return nil, status.Error(codes.Aborted, "shipment order status changed, retry")
	}
	return loadShipmentOrder(l.ctx, l.svcCtx, tenant, in.Id)
}
