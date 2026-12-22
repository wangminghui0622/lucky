package customer

import (
	"context"
	"strconv"

	"lucky/apps/admin-gateway/internal/svc"
	"lucky/apps/admin-gateway/internal/types"
	"lucky/apps/gacha/gacha"

	"github.com/zeromicro/go-zero/core/logx"
)

type WarehouseOrderLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewWarehouseOrderLogic(ctx context.Context, svcCtx *svc.ServiceContext) *WarehouseOrderLogic {
	return &WarehouseOrderLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *WarehouseOrderLogic) List(req *types.ListWarehouseOrdersReq) (*types.ListWarehouseOrdersResp, error) {
	page := req.Page
	if page <= 0 {
		page = 1
	}
	pageSize := req.PageSize
	if pageSize <= 0 {
		pageSize = 15
	}
	reply, err := l.svcCtx.GachaRpc.ListAdminWarehouseOrders(l.ctx, &gacha.ListAdminWarehouseOrdersRequest{
		TenantId: int64(customerTenant(l.ctx)), Keyword: req.Keyword, Status: req.Status,
		Page: uint32(page), PageSize: uint32(pageSize),
	})
	if err != nil {
		return nil, err
	}
	out := &types.ListWarehouseOrdersResp{
		Items: make([]types.WarehouseOrderResp, 0, len(reply.Items)),
		Total: strconv.FormatUint(reply.Total, 10),
	}
	for _, item := range reply.Items {
		out.Items = append(out.Items, types.WarehouseOrderResp{
			Id: strconv.FormatInt(item.Id, 10), AssetId: strconv.FormatInt(item.Id, 10),
			OrderNo: item.OrderNo, UserId: strconv.FormatInt(item.UserId, 10),
			ItemName: item.ItemName, CoverUrl: item.CoverUrl, SourceType: item.SourceType,
			SourceLabel: item.SourceLabel, PaymentMethod: "-", PayableFen: 0,
			Status: item.Status, StatusLabel: item.StatusLabel,
			AcquiredAtUnixMillis: millisString(item.AcquiredAtUnixMillis),
			OrderItemCount:       int32(item.OrderItemCount), GroupColorIndex: int32(item.GroupColorIndex),
		})
	}
	return out, nil
}
