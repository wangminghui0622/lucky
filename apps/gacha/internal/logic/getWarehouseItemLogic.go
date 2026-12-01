package logic

import (
	"context"

	"lucky/apps/gacha/gacha"
	"lucky/apps/gacha/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetWarehouseItemLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewGetWarehouseItemLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetWarehouseItemLogic {
	return &GetWarehouseItemLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func (l *GetWarehouseItemLogic) GetWarehouseItem(in *gacha.GetWarehouseItemRequest) (*gacha.WarehouseItemResponse, error) {
	item, err := l.svcCtx.Store.GetWarehouseItem(l.ctx, in.UserId, in.ItemId)
	if err != nil {
		return nil, mapError(l.ctx, err)
	}
	return &gacha.WarehouseItemResponse{Item: toWarehouseItem(item)}, nil
}
