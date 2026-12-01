package gacha

import (
	"context"

	"lucky/apps/gacha/gacha"
	"lucky/apps/gateway/internal/svc"
	"lucky/apps/gateway/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type WarehouseItemLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewWarehouseItemLogic(ctx context.Context, svcCtx *svc.ServiceContext) *WarehouseItemLogic {
	return &WarehouseItemLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *WarehouseItemLogic) WarehouseItem(req *types.WarehouseItemReq) (*types.WarehouseItemResp, error) {
	userID, err := currentUser(l.ctx)
	if err != nil {
		return nil, err
	}
	resp, err := l.svcCtx.GachaRpc.GetWarehouseItem(l.ctx, &gacha.GetWarehouseItemRequest{
		UserId: userID,
		ItemId: req.ItemId,
	})
	if err != nil {
		return nil, err
	}
	return &types.WarehouseItemResp{Item: toWarehouseItem(resp.Item)}, nil
}
