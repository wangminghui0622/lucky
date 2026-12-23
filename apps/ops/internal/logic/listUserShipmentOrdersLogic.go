package logic

import (
	"context"
	"strings"

	"lucky/apps/ops/internal/svc"
	"lucky/apps/ops/ops"

	"github.com/zeromicro/go-zero/core/logx"
)

type ListUserShipmentOrdersLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewListUserShipmentOrdersLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListUserShipmentOrdersLogic {
	return &ListUserShipmentOrdersLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

// ListUserShipmentOrders 用户侧发货单列表：状态 1/2/3 不展示，8 备货中起可见。
func (l *ListUserShipmentOrdersLogic) ListUserShipmentOrders(in *ops.ListUserShipmentOrdersRequest) (*ops.ListShipmentOrdersReply, error) {
	if in.TenantId == 0 || in.UserId == 0 {
		return &ops.ListShipmentOrdersReply{}, nil
	}
	where := []string{"tenant_id=?", "user_id=?", "status NOT IN (?, ?, ?)"}
	args := []any{in.TenantId, in.UserId,
		ShipmentOrderStatusPendingPayment, ShipmentOrderStatusPendingFinal, ShipmentOrderStatusPendingShipment}
	if in.Status != 0 {
		where = append(where, "status=?")
		args = append(args, in.Status)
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
	if err := l.svcCtx.DB.WithContext(l.ctx).Raw(`SELECT COUNT(*) AS count`+base, args...).Scan(&total).Error; err != nil {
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
		items, err := loadShipmentItems(l.ctx, l.svcCtx, in.TenantId, rows[i].ID)
		if err != nil {
			return nil, err
		}
		out.Items = append(out.Items, shipmentToProto(&rows[i], items))
	}
	return out, nil
}
