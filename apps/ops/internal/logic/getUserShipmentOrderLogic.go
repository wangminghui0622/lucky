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

type GetUserShipmentOrderLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewGetUserShipmentOrderLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetUserShipmentOrderLogic {
	return &GetUserShipmentOrderLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func (l *GetUserShipmentOrderLogic) GetUserShipmentOrder(in *ops.GetUserShipmentOrderRequest) (*ops.ShipmentOrder, error) {
	order, err := loadUserShipmentOrder(l.ctx, l.svcCtx, in.TenantId, in.UserId, in.OrderNo)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, status.Error(codes.NotFound, "shipment order not found")
	}
	return order, err
}
