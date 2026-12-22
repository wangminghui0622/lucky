package logic

import (
	"context"

	"lucky/apps/gacha/gacha"
	"lucky/apps/gacha/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
)

type MarkWarehouseItemsShippedLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewMarkWarehouseItemsShippedLogic(ctx context.Context, svcCtx *svc.ServiceContext) *MarkWarehouseItemsShippedLogic {
	return &MarkWarehouseItemsShippedLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *MarkWarehouseItemsShippedLogic) MarkWarehouseItemsShipped(in *gacha.MarkWarehouseItemsShippedRequest) (*gacha.MarkWarehouseItemsShippedResponse, error) {
	if in.UserId <= 0 || len(in.ItemIds) == 0 {
		return &gacha.MarkWarehouseItemsShippedResponse{}, nil
	}
	updated, err := l.svcCtx.Store.MarkWarehouseItemsShipped(l.ctx, in.UserId, in.ItemIds)
	if err != nil {
		return nil, mapError(l.ctx, err)
	}
	return &gacha.MarkWarehouseItemsShippedResponse{Updated: uint32(updated)}, nil
}
