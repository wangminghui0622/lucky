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

type GetShipmentOrderLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewGetShipmentOrderLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetShipmentOrderLogic {
	return &GetShipmentOrderLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func (l *GetShipmentOrderLogic) GetShipmentOrder(in *ops.GetShipmentOrderRequest) (*ops.ShipmentOrder, error) {
	tenant := in.TenantId
	if tenant == 0 {
		tenant = authzTenant(l.ctx)
	}
	order, err := loadShipmentOrder(l.ctx, l.svcCtx, tenant, in.Id)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, status.Error(codes.NotFound, "shipment order not found")
	}
	return order, err
}
