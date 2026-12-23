package gacha

import (
	"context"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"

	"lucky/apps/gacha/gacha"
	"lucky/apps/gateway/internal/svc"
	"lucky/apps/gateway/internal/types"
	"lucky/apps/ops/ops"
	"lucky/pkg/utils/tenantctx"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type ShipOrderLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewShipOrderLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ShipOrderLogic {
	return &ShipOrderLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

var shipPhonePattern = regexp.MustCompile(`^1[3-9]\d{9}$`)

func shipOrderStatusText(value int32) string {
	switch value {
	case 1:
		return "待付款"
	case 2:
		return "待支付尾款"
	case 3:
		return "待备货"
	case 4:
		return "待收货"
	case 5:
		return "已签收"
	case 6:
		return "已关闭"
	case 7:
		return "已取消"
	case 8:
		return "备货中"
	default:
		return "处理中"
	}
}

func shipAfterSaleStatus(status int32, released bool) string {
	switch status {
	case 7:
		if released {
			return "USER_CANCELED_RETURNED"
		}
		return "USER_CANCELED"
	case 6:
		if released {
			return "CLOSED_RETURNED"
		}
		return "CLOSED"
	default:
		return "NONE"
	}
}

func shipFreightFen(itemCount int) int64 {
	if itemCount >= 5 {
		return 0
	}
	return 1000
}

func toShipOrder(item *ops.ShipmentOrder) types.WarehouseShipOrder {
	if item == nil {
		return types.WarehouseShipOrder{}
	}
	itemCount := len(item.Items)
	if itemCount == 0 {
		itemCount = int(item.ItemCount)
	}
	out := types.WarehouseShipOrder{
		OrderId: strconv.FormatUint(item.Id, 10), OrderNo: item.OrderNo,
		Status: item.Status, StatusText: shipOrderStatusText(item.Status),
		ItemCount: int32(itemCount), FreightFen: shipFreightFen(itemCount),
		CreatedAt: item.CreatedAtUnixMillis / 1000, CreatedAtUnixMillis: item.CreatedAtUnixMillis,
		PaidAtUnixMillis: item.PaidAtUnixMillis, ShippedAtUnixMillis: item.ShippedAtUnixMillis,
		CompletedAtUnixMillis: item.CompletedAtUnixMillis, ClosedAtUnixMillis: item.ClosedAtUnixMillis,
		ClosedBy: item.ClosedBy, CloseReason: item.CloseReason, AssetsReleased: item.AssetsReleased,
		AfterSaleStatus: shipAfterSaleStatus(item.Status, item.AssetsReleased),
		CanCancel:       item.Status == 3,
		ReceiverName:    item.ReceiverName, ReceiverPhone: item.ReceiverPhone,
		ReceiverAddress: item.ReceiverAddress, LogisticsCompany: item.LogisticsCompany,
		TrackingNo: item.TrackingNo, Remark: item.Remark,
		Items: make([]types.WarehouseShipOrderItem, 0, len(item.Items)),
	}
	for _, row := range item.Items {
		id := strconv.FormatUint(row.Id, 10)
		warehouseID := strconv.FormatUint(row.WarehouseItemId, 10)
		out.Items = append(out.Items, types.WarehouseShipOrderItem{
			Id: id, AssetId: warehouseID, WarehouseItemId: warehouseID,
			BoxId: int64(row.BoxId), ItemName: row.ItemName, ImageUrl: row.ImageUrl,
			Quantity: int32(row.Quantity), CreatedAtUnixMillis: row.CreatedAtUnixMillis,
		})
	}
	return out
}

func (l *ShipOrderLogic) currentIDs() (int64, int64, error) {
	userID, err := currentUser(l.ctx)
	if err != nil {
		return 0, 0, err
	}
	tenant, err := tenantctx.FromContext(l.ctx)
	if err != nil || tenant <= 0 {
		return 0, 0, status.Error(codes.Unauthenticated, "tenant_id missing")
	}
	return tenant, userID, nil
}

func (l *ShipOrderLogic) List(req *types.WarehouseShipOrderListReq) (*types.WarehouseShipOrderListResp, error) {
	tenant, userID, err := l.currentIDs()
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
	if pageSize > 100 {
		pageSize = 100
	}
	reply, err := l.svcCtx.OpsRpc.ListUserShipmentOrders(l.ctx, &ops.ListUserShipmentOrdersRequest{
		TenantId: uint64(tenant), UserId: uint64(userID), Status: req.Status,
		Page: uint32(page), PageSize: uint32(pageSize),
	})
	if err != nil {
		return nil, err
	}
	out := &types.WarehouseShipOrderListResp{List: make([]types.WarehouseShipOrder, 0, len(reply.Items))}
	for _, item := range reply.Items {
		out.List = append(out.List, toShipOrder(item))
	}
	if len(out.List) == pageSize {
		out.NextPageToken = strconv.Itoa(page * pageSize)
	}
	return out, nil
}

func (l *ShipOrderLogic) Get(req *types.WarehouseShipOrderNoReq) (*types.WarehouseShipOrder, error) {
	tenant, userID, err := l.currentIDs()
	if err != nil {
		return nil, err
	}
	item, err := l.svcCtx.OpsRpc.GetUserShipmentOrder(l.ctx, &ops.GetUserShipmentOrderRequest{
		TenantId: uint64(tenant), UserId: uint64(userID), OrderNo: req.OrderNo,
	})
	if err != nil {
		return nil, err
	}
	out := toShipOrder(item)
	if out.Status <= 3 {
		return nil, status.Error(codes.NotFound, "shipment order not found")
	}
	return &out, nil
}

func (l *ShipOrderLogic) Cancel(req *types.WarehouseShipOrderNoReq) (*types.WarehouseShipOrder, error) {
	tenant, userID, err := l.currentIDs()
	if err != nil {
		return nil, err
	}
	// CancelUserShipmentOrder keeps status 3 orders cancellable; no hidden check here.
	item, err := l.svcCtx.OpsRpc.CancelUserShipmentOrder(l.ctx, &ops.CancelUserShipmentOrderRequest{
		TenantId: uint64(tenant), UserId: uint64(userID), OrderNo: req.OrderNo,
	})
	if err != nil {
		return nil, err
	}
	out := toShipOrder(item)
	return &out, nil
}

func (l *ShipOrderLogic) Receive(req *types.WarehouseShipOrderNoReq) (*types.WarehouseShipOrder, error) {
	tenant, userID, err := l.currentIDs()
	if err != nil {
		return nil, err
	}
	if existing, getErr := l.svcCtx.OpsRpc.GetUserShipmentOrder(l.ctx, &ops.GetUserShipmentOrderRequest{
		TenantId: uint64(tenant), UserId: uint64(userID), OrderNo: req.OrderNo,
	}); getErr == nil && existing != nil && existing.Status <= 3 {
		return nil, status.Error(codes.NotFound, "shipment order not found")
	}
	item, err := l.svcCtx.OpsRpc.ReceiveUserShipmentOrder(l.ctx, &ops.ReceiveUserShipmentOrderRequest{
		TenantId: uint64(tenant), UserId: uint64(userID), OrderNo: req.OrderNo,
	})
	if err != nil {
		return nil, err
	}
	out := toShipOrder(item)
	return &out, nil
}

func (l *ShipOrderLogic) Create(req *types.CreateWarehouseShipOrderReq) (*types.WarehouseShipOrder, error) {
	tenant, userID, err := l.currentIDs()
	if err != nil {
		return nil, err
	}
	name := strings.TrimSpace(req.ReceiverName)
	phone := strings.TrimSpace(req.ReceiverPhone)
	address := strings.TrimSpace(req.ReceiverAddress)
	remark := strings.TrimSpace(req.Remark)
	if name == "" || utf8.RuneCountInString(name) > 64 {
		return nil, status.Error(codes.InvalidArgument, "receiver name is invalid")
	}
	if !shipPhonePattern.MatchString(phone) {
		return nil, status.Error(codes.InvalidArgument, "receiver phone is invalid")
	}
	if address == "" || utf8.RuneCountInString(address) > 300 {
		return nil, status.Error(codes.InvalidArgument, "receiver address is invalid")
	}
	if utf8.RuneCountInString(remark) > 50 {
		return nil, status.Error(codes.InvalidArgument, "remark is too long")
	}
	ids := make([]int64, 0, len(req.ItemIds)+len(req.AssetIds))
	seen := make(map[int64]struct{})
	for _, id := range req.ItemIds {
		if id > 0 {
			if _, ok := seen[id]; !ok {
				seen[id] = struct{}{}
				ids = append(ids, id)
			}
		}
	}
	for _, raw := range req.AssetIds {
		id, parseErr := strconv.ParseInt(strings.TrimSpace(raw), 10, 64)
		if parseErr != nil || id <= 0 {
			return nil, status.Error(codes.InvalidArgument, "invalid asset id")
		}
		if _, ok := seen[id]; !ok {
			seen[id] = struct{}{}
			ids = append(ids, id)
		}
	}
	if len(ids) == 0 || len(ids) > 100 {
		return nil, status.Error(codes.InvalidArgument, "shipment items are required")
	}
	items := make([]*ops.CreateUserShipmentOrderItem, 0, len(ids))
	for _, id := range ids {
		resp, err := l.svcCtx.GachaRpc.GetWarehouseItem(l.ctx, &gacha.GetWarehouseItemRequest{
			UserId: userID, ItemId: id,
		})
		if err != nil {
			return nil, err
		}
		item := resp.GetItem()
		if item == nil {
			return nil, status.Error(codes.NotFound, "warehouse item not found")
		}
		if item.Status != gacha.WarehouseStatus_WAREHOUSE_STATUS_IN_WAREHOUSE {
			return nil, status.Error(codes.FailedPrecondition, "warehouse item is not available for shipping")
		}
		if item.ItemType != gacha.WarehouseItemType_WAREHOUSE_ITEM_TYPE_GOODS {
			return nil, status.Error(codes.FailedPrecondition, "warehouse item cannot be shipped")
		}
		boxID := uint64(item.BoxTemplateId)
		if boxID == 0 {
			boxID = uint64(item.PoolId)
		}
		items = append(items, &ops.CreateUserShipmentOrderItem{
			WarehouseItemId: uint64(item.Id), BoxId: boxID,
			ItemName: item.Name, ImageUrl: item.ImageUrl, Quantity: 1,
		})
	}
	item, err := l.svcCtx.OpsRpc.CreateUserShipmentOrder(l.ctx, &ops.CreateUserShipmentOrderRequest{
		TenantId: uint64(tenant), UserId: uint64(userID),
		ReceiverName: name, ReceiverPhone: phone, ReceiverAddress: address,
		Remark: remark, Items: items,
	})
	if err != nil {
		return nil, err
	}
	// 发货申请落库后把吉仓商品标记为已发货；失败只记录日志，避免已创建的发货单被误报失败。
	if _, markErr := l.svcCtx.GachaRpc.MarkWarehouseItemsShipped(l.ctx, &gacha.MarkWarehouseItemsShippedRequest{
		UserId: userID, ItemIds: ids,
	}); markErr != nil {
		l.Logger.Errorf("mark warehouse items shipped request=%s: %v", item.OrderNo, markErr)
	}
	out := toShipOrder(item)
	return &out, nil
}
