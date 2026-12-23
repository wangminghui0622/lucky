package gacha

import (
	"context"

	"lucky/apps/gacha/gacha"
	"lucky/apps/gateway/internal/svc"
	"lucky/apps/gateway/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type WarehouseLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewWarehouseLogic(ctx context.Context, svcCtx *svc.ServiceContext) *WarehouseLogic {
	return &WarehouseLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *WarehouseLogic) Warehouse(req *types.WarehouseListReq) (*types.WarehouseListResp, error) {
	userID, err := currentUser(l.ctx)
	if err != nil {
		return nil, err
	}
	page := req.Page
	if page <= 0 {
		page = 1
	}
	pageSize := req.PageSize
	if pageSize <= 0 {
		pageSize = 100
	}
	resp, err := l.svcCtx.GachaRpc.ListWarehouse(l.ctx, &gacha.ListWarehouseRequest{
		UserId:    userID,
		ItemType:  gacha.WarehouseItemType(req.ItemType),
		Status:    gacha.WarehouseStatus(req.Status),
		PageSize:  int32(pageSize),
		PageToken: pageToken(page, pageSize),
	})
	if err != nil {
		return nil, err
	}
	out := &types.WarehouseListResp{
		List:          make([]types.WarehouseItem, 0, len(resp.Items)),
		NextPageToken: resp.NextPageToken,
	}
	for _, item := range resp.Items {
		out.List = append(out.List, toWarehouseItem(item))
	}
	return out, nil
}
