package logic

import (
	"context"

	"lucky/apps/gacha/gacha"
	"lucky/apps/gacha/internal/svc"
	"lucky/pkg/utils/tenantctx"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type ListAdminWarehouseOrdersLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewListAdminWarehouseOrdersLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListAdminWarehouseOrdersLogic {
	return &ListAdminWarehouseOrdersLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func warehouseOrderSourceLabel(source string) string {
	switch source {
	case "gashapon":
		return "吉祥赏"
	case "infinite":
		return "无限赏"
	case "match":
		return "对对碰"
	case "box":
		return "开箱"
	default:
		return source
	}
}

func warehouseOrderStatusLabel(value int32) string {
	switch value {
	case 1:
		return "在库"
	case 2:
		return "已开箱"
	case 3:
		return "已过期"
	case 4:
		return "已发货"
	default:
		return "未知"
	}
}

func (l *ListAdminWarehouseOrdersLogic) ListAdminWarehouseOrders(in *gacha.ListAdminWarehouseOrdersRequest) (*gacha.ListAdminWarehouseOrdersResponse, error) {
	tenant := in.TenantId
	if tenant == 0 {
		value, err := tenantctx.FromContext(l.ctx)
		if err != nil || value <= 0 {
			return nil, status.Error(codes.Unauthenticated, "tenant_id missing")
		}
		tenant = value
	}
	ctx := tenantctx.WithTenant(l.ctx, tenant)
	page := int(in.Page)
	if page <= 0 {
		page = 1
	}
	pageSize := int(in.PageSize)
	if pageSize <= 0 {
		pageSize = 15
	}
	if pageSize > 100 {
		pageSize = 100
	}
	items, total, err := l.svcCtx.Store.ListAdminWarehouseOrders(ctx, in.Keyword, in.Status, (page-1)*pageSize, pageSize)
	if err != nil {
		return nil, mapError(l.ctx, err)
	}
	out := &gacha.ListAdminWarehouseOrdersResponse{
		Items: make([]*gacha.AdminWarehouseOrder, 0, len(items)),
		Total: uint64(total),
	}
	for i := range items {
		item := &items[i]
		orderNo := item.SourceRequestID
		if orderNo == "" {
			orderNo = item.SourceKey
		}
		quantity := item.Quantity
		if quantity <= 0 {
			quantity = 1
		}
		out.Items = append(out.Items, &gacha.AdminWarehouseOrder{
			Id: item.ID, UserId: item.UserID, OrderNo: orderNo, ItemName: item.Name,
			CoverUrl: item.ImageURL, SourceType: item.SourceType,
			SourceLabel: warehouseOrderSourceLabel(item.SourceType),
			Status:      item.Status, StatusLabel: warehouseOrderStatusLabel(item.Status),
			AcquiredAtUnixMillis: item.CreatedAt.UnixMilli(), Quantity: quantity,
			OrderItemCount: 1, GroupColorIndex: 0,
		})
	}
	return out, nil
}
