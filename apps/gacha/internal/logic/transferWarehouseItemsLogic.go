package logic

import (
	"context"

	"lucky/apps/gacha/gacha"
	"lucky/apps/gacha/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
)

type TransferWarehouseItemsLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewTransferWarehouseItemsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *TransferWarehouseItemsLogic {
	return &TransferWarehouseItemsLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *TransferWarehouseItemsLogic) TransferWarehouseItems(in *gacha.TransferWarehouseItemsRequest) (*gacha.TransferWarehouseItemsResponse, error) {
	updated, err := l.svcCtx.Store.TransferWarehouseItems(l.ctx, in.FromUserId, in.ToUserId, in.ItemIds)
	if err != nil {
		return nil, mapError(l.ctx, err)
	}
	return &gacha.TransferWarehouseItemsResponse{Updated: uint32(updated)}, nil
}
