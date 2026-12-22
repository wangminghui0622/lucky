package logic

import (
	"context"
	"strings"
	"unicode/utf8"

	"lucky/apps/ops/internal/svc"
	"lucky/apps/ops/ops"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type CloseShipmentOrderLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewCloseShipmentOrderLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CloseShipmentOrderLogic {
	return &CloseShipmentOrderLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func (l *CloseShipmentOrderLogic) CloseShipmentOrder(in *ops.CloseShipmentOrderRequest) (*ops.ShipmentOrder, error) {
	tenant := in.TenantId
	if tenant == 0 {
		tenant = authzTenant(l.ctx)
	}
	targetStatus := in.Status
	if targetStatus == StatusUnspecified {
		targetStatus = ShipmentOrderStatusClosed
	}
	reason := strings.TrimSpace(in.Reason)
	if reason == "" {
		reason = "后台关闭"
	}
	if utf8.RuneCountInString(reason) > 255 {
		return nil, status.Error(codes.InvalidArgument, "close reason too long")
	}
	res := l.svcCtx.DB.WithContext(l.ctx).Exec(`UPDATE admin_shipment_orders
		SET status=?, completed_at=NOW(), closed_at=NOW(), closed_by='admin', close_reason=?, assets_released=0, updated_at=NOW()
		WHERE tenant_id=? AND id=?`, targetStatus, reason, tenant, in.Id)
	if res.Error != nil {
		return nil, res.Error
	}
	if res.RowsAffected == 0 {
		return nil, status.Error(codes.NotFound, "shipment order not found")
	}
	return loadShipmentOrder(l.ctx, l.svcCtx, tenant, in.Id)
}
