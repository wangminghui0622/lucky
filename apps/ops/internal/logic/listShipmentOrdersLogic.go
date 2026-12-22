package logic

import (
	"context"
	"strconv"
	"strings"

	"lucky/apps/ops/internal/svc"
	"lucky/apps/ops/ops"

	"github.com/zeromicro/go-zero/core/logx"
	"gorm.io/gorm"
)

type ListShipmentOrdersLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewListShipmentOrdersLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListShipmentOrdersLogic {
	return &ListShipmentOrdersLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func (l *ListShipmentOrdersLogic) ListShipmentOrders(in *ops.ListShipmentOrdersRequest) (*ops.ListShipmentOrdersReply, error) {
	tenant := in.TenantId
	if tenant == 0 {
		tenant = authzTenant(l.ctx)
	}
	where := []string{"tenant_id=?"}
	args := []any{tenant}
	if keyword := strings.TrimSpace(in.Keyword); keyword != "" {
		if userID, err := strconv.ParseInt(keyword, 10, 64); err == nil {
			where = append(where, "user_id=?")
			args = append(args, userID)
		} else {
			where = append(where, "order_no LIKE ?")
			args = append(args, "%"+keyword+"%")
		}
	}
	if in.Status != StatusUnspecified {
		where = append(where, "status=?")
		args = append(args, in.Status)
	}
	if in.PendingOnly {
		where = append(where, "status IN (?, ?)")
		args = append(args, ShipmentOrderStatusPendingShipment, ShipmentOrderStatusPreparing)
	}
	if in.ShippedOnly {
		where = append(where, "status=?")
		args = append(args, ShipmentOrderStatusPendingReceipt)
	}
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
	base := ` FROM admin_shipment_orders WHERE ` + strings.Join(where, " AND ")
	var total struct {
		Count int64 `gorm:"column:count"`
	}
	countArgs := append([]any{}, args...)
	if err := l.svcCtx.DB.WithContext(l.ctx).Raw(`SELECT COUNT(*) AS count`+base, countArgs...).Scan(&total).Error; err != nil {
		return nil, err
	}
	var rows []shipmentOrderRow
	query := `SELECT id, order_no, user_id, reservation_id, status, created_at, paid_at, submitted_days, shipped_at,
		completed_at, closed_at, closed_by, close_reason, assets_released, remark, receiver_name, receiver_phone,
		receiver_address, logistics_company, tracking_no` +
		base + ` ORDER BY created_at DESC, id DESC LIMIT ? OFFSET ?`
	queryArgs := append(append([]any{}, args...), pageSize, (page-1)*pageSize)
	if err := l.svcCtx.DB.WithContext(l.ctx).Raw(query, queryArgs...).Scan(&rows).Error; err != nil {
		return nil, err
	}
	out := &ops.ListShipmentOrdersReply{Items: make([]*ops.ShipmentOrder, 0, len(rows)), Total: uint64(total.Count)}
	for i := range rows {
		items, err := loadShipmentItems(l.ctx, l.svcCtx, tenant, rows[i].ID)
		if err != nil {
			return nil, err
		}
		out.Items = append(out.Items, shipmentToProto(&rows[i], items))
	}
	return out, nil
}

func loadShipmentItems(ctx context.Context, svcCtx *svc.ServiceContext, tenant, orderID uint64) ([]*ops.ShipmentOrderItem, error) {
	var rows []shipmentItemRow
	if err := svcCtx.DB.WithContext(ctx).Raw(`SELECT id, warehouse_item_id, box_id, item_name, image_url,
		quantity, created_at FROM admin_shipment_items WHERE tenant_id=? AND order_id=? ORDER BY id`,
		tenant, orderID).Scan(&rows).Error; err != nil {
		return nil, err
	}
	out := make([]*ops.ShipmentOrderItem, 0, len(rows))
	for _, row := range rows {
		out = append(out, &ops.ShipmentOrderItem{
			Id: row.ID, WarehouseItemId: row.WarehouseItemID, BoxId: row.BoxID,
			ItemName: row.ItemName, ImageUrl: row.ImageURL, Quantity: row.Quantity,
			CreatedAtUnixMillis: row.CreatedAt.UnixMilli(),
		})
	}
	return out, nil
}

func shipmentToProto(row *shipmentOrderRow, items []*ops.ShipmentOrderItem) *ops.ShipmentOrder {
	out := &ops.ShipmentOrder{
		Id: row.ID, OrderNo: row.OrderNo, UserId: row.UserID, Status: row.Status,
		CreatedAtUnixMillis: row.CreatedAt.UnixMilli(), SubmittedDays: row.SubmittedDays,
		Remark: row.Remark, ReceiverName: row.ReceiverName, ReceiverPhone: row.ReceiverPhone,
		ReceiverAddress: row.ReceiverAddress, LogisticsCompany: row.LogisticsCompany,
		TrackingNo: row.TrackingNo, Items: items, ItemCount: uint32(len(items)),
	}
	if row.PaidAt != nil {
		out.PaidAtUnixMillis = row.PaidAt.UnixMilli()
	}
	if row.ShippedAt != nil {
		out.ShippedAtUnixMillis = row.ShippedAt.UnixMilli()
	}
	if row.CompletedAt != nil {
		out.CompletedAtUnixMillis = row.CompletedAt.UnixMilli()
	}
	out.ReservationId = row.ReservationID
	out.ClosedBy = row.ClosedBy
	out.CloseReason = row.CloseReason
	out.AssetsReleased = row.AssetsReleased != 0
	if row.ClosedAt != nil {
		out.ClosedAtUnixMillis = row.ClosedAt.UnixMilli()
	}
	return out
}

func loadShipmentOrder(ctx context.Context, svcCtx *svc.ServiceContext, tenant, id uint64) (*ops.ShipmentOrder, error) {
	var row shipmentOrderRow
	if err := svcCtx.DB.WithContext(ctx).Raw(`SELECT id, order_no, user_id, reservation_id, status, created_at, paid_at,
		submitted_days, shipped_at, completed_at, closed_at, closed_by, close_reason, assets_released,
		remark, receiver_name, receiver_phone, receiver_address, logistics_company, tracking_no
		FROM admin_shipment_orders WHERE tenant_id=? AND id=?`, tenant, id).
		Scan(&row).Error; err != nil {
		return nil, err
	}
	if row.ID == 0 {
		return nil, gorm.ErrRecordNotFound
	}
	items, err := loadShipmentItems(ctx, svcCtx, tenant, id)
	if err != nil {
		return nil, err
	}
	return shipmentToProto(&row, items), nil
}
