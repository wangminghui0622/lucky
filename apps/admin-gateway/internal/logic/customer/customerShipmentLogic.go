package customer

import (
	"strconv"

	"lucky/apps/admin-gateway/internal/types"
	"lucky/apps/ops/ops"
)

func toShipmentOrder(item *ops.ShipmentOrder) types.ShipmentOrderResp {
	out := types.ShipmentOrderResp{
		Id: strconv.FormatUint(item.Id, 10), OrderNo: item.OrderNo, UserId: strconv.FormatUint(item.UserId, 10),
		ReservationId: strconv.FormatUint(item.ReservationId, 10),
		Status:        shipmentStatusName(item.Status), CreatedAtUnixMillis: millisString(item.CreatedAtUnixMillis),
		PaidAtUnixMillis: millisString(item.PaidAtUnixMillis), SubmittedDays: item.SubmittedDays,
		ShippedAtUnixMillis: millisString(item.ShippedAtUnixMillis), CompletedAtUnixMillis: millisString(item.CompletedAtUnixMillis),
		ClosedAtUnixMillis: millisString(item.ClosedAtUnixMillis), ClosedBy: item.ClosedBy,
		CloseReason: item.CloseReason, AssetsReleased: item.AssetsReleased,
		AfterSaleStatus: shipmentAfterSaleStatus(item.Status, item.AssetsReleased),
		Remark:          item.Remark, ReceiverName: item.ReceiverName, ReceiverPhone: item.ReceiverPhone,
		ReceiverAddress: item.ReceiverAddress, LogisticsCompany: item.LogisticsCompany, TrackingNo: item.TrackingNo,
		ItemCount: item.ItemCount, Items: make([]types.ShipmentOrderItemResp, 0, len(item.Items)),
	}
	for _, row := range item.Items {
		out.Items = append(out.Items, types.ShipmentOrderItemResp{
			Id: strconv.FormatUint(row.Id, 10), WarehouseItemId: strconv.FormatUint(row.WarehouseItemId, 10),
			BoxId: strconv.FormatUint(row.BoxId, 10), ItemName: row.ItemName, ImageUrl: row.ImageUrl,
			Quantity: row.Quantity, CreatedAtUnixMillis: millisString(row.CreatedAtUnixMillis),
		})
	}
	return out
}

func (l *CustomerOrdersLogic) ListShipment(req *types.ListShipmentOrdersReq) (*types.ListShipmentOrdersResp, error) {
	reply, err := l.svcCtx.OpsRpc.ListShipmentOrders(l.ctx, &ops.ListShipmentOrdersRequest{
		TenantId: customerTenant(l.ctx), Keyword: req.Keyword, Status: req.Status,
		PendingOnly: req.PendingOnly, ShippedOnly: req.ShippedOnly,
		Page: uint32(req.Page), PageSize: uint32(req.PageSize),
	})
	if err != nil {
		return nil, err
	}
	out := &types.ListShipmentOrdersResp{Items: make([]types.ShipmentOrderResp, 0, len(reply.Items)), Total: strconv.FormatUint(reply.Total, 10)}
	for _, item := range reply.Items {
		out.Items = append(out.Items, toShipmentOrder(item))
	}
	return out, nil
}

func (l *CustomerOrdersLogic) GetShipment(req *types.GetShipmentOrderReq) (*types.ShipmentOrderResp, error) {
	item, err := l.svcCtx.OpsRpc.GetShipmentOrder(l.ctx, &ops.GetShipmentOrderRequest{
		TenantId: customerTenant(l.ctx), Id: uint64(req.Id),
	})
	if err != nil {
		return nil, err
	}
	out := toShipmentOrder(item)
	return &out, nil
}

func (l *CustomerOrdersLogic) UpdateShipment(req *types.UpdateShipmentOrderReq) (*types.ShipmentOrderResp, error) {
	item, err := l.svcCtx.OpsRpc.UpdateShipmentOrder(l.ctx, &ops.UpdateShipmentOrderRequest{
		TenantId: customerTenant(l.ctx), Id: uint64(req.Id), Status: req.Status, Remark: req.Remark,
		ReceiverName: req.ReceiverName, ReceiverPhone: req.ReceiverPhone, ReceiverAddress: req.ReceiverAddress,
		LogisticsCompany: req.LogisticsCompany, TrackingNo: req.TrackingNo,
		ShippedAtUnixMillis: req.ShippedAtUnixMillis, CompletedAtUnixMillis: req.CompletedAtUnixMillis,
	})
	if err != nil {
		return nil, err
	}
	out := toShipmentOrder(item)
	return &out, nil
}

func shipmentAfterSaleStatus(status int32, assetsReleased bool) string {
	switch status {
	case 7:
		if assetsReleased {
			return "USER_CANCELED_RETURNED"
		}
		return "USER_CANCELED"
	case 6:
		if assetsReleased {
			return "CLOSED_RETURNED"
		}
		return "CLOSED"
	default:
		return "NONE"
	}
}

func (l *CustomerOrdersLogic) CloseShipment(req *types.CloseShipmentOrderReq) (*types.ShipmentOrderResp, error) {
	item, err := l.svcCtx.OpsRpc.CloseShipmentOrder(l.ctx, &ops.CloseShipmentOrderRequest{
		TenantId: customerTenant(l.ctx), Id: uint64(req.Id), Status: req.Status, Reason: req.Reason,
	})
	if err != nil {
		return nil, err
	}
	out := toShipmentOrder(item)
	return &out, nil
}

func (l *CustomerOrdersLogic) PrepareShipment(req *types.PrepareShipmentOrderReq) (*types.ShipmentOrderResp, error) {
	item, err := l.svcCtx.OpsRpc.PrepareShipmentOrder(l.ctx, &ops.PrepareShipmentOrderRequest{
		TenantId: customerTenant(l.ctx), Id: uint64(req.Id),
	})
	if err != nil {
		return nil, err
	}
	out := toShipmentOrder(item)
	return &out, nil
}

func (l *CustomerOrdersLogic) ShipShipment(req *types.ShipShipmentOrderReq) (*types.ShipmentOrderResp, error) {
	item, err := l.svcCtx.OpsRpc.ShipShipmentOrder(l.ctx, &ops.ShipShipmentOrderRequest{
		TenantId: customerTenant(l.ctx), Id: uint64(req.Id),
		LogisticsCompany: req.LogisticsCompany, TrackingNo: req.TrackingNo,
		ShippedAtUnixMillis: req.ShippedAtUnixMillis,
	})
	if err != nil {
		return nil, err
	}
	out := toShipmentOrder(item)
	return &out, nil
}

func (l *CustomerOrdersLogic) ListSms(req *types.ListSmsRecordsReq) (*types.ListSmsRecordsResp, error) {
	reply, err := l.svcCtx.OpsRpc.ListSmsRecords(l.ctx, &ops.ListSmsRecordsRequest{
		TenantId: customerTenant(l.ctx), Keyword: req.Keyword, Status: req.Status,
		Page: uint32(req.Page), PageSize: uint32(req.PageSize),
	})
	if err != nil {
		return nil, err
	}
	out := &types.ListSmsRecordsResp{Items: make([]types.SmsRecordResp, 0, len(reply.Items)), Total: strconv.FormatUint(reply.Total, 10)}
	for _, item := range reply.Items {
		out.Items = append(out.Items, types.SmsRecordResp{
			Id: strconv.FormatUint(item.Id, 10), UserId: strconv.FormatUint(item.UserId, 10),
			Phone: item.Phone, Scene: item.Scene, Content: item.Content, Status: item.Status,
			SentAtUnixMillis: millisString(item.SentAtUnixMillis), CreatedAtUnixMillis: millisString(item.CreatedAtUnixMillis),
			ErrorMessage: item.ErrorMessage,
		})
	}
	return out, nil
}
