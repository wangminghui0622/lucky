package logic

import (
	"context"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"lucky/apps/ops/internal/svc"
	"lucky/apps/ops/ops"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"gorm.io/gorm"
)

type CreateUserShipmentOrderLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewCreateUserShipmentOrderLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CreateUserShipmentOrderLogic {
	return &CreateUserShipmentOrderLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

// CreateUserShipmentOrder 用户提交发货申请，初始状态 3 待备货（用户列表隐藏，后台备货后变 8 可见）。
func (l *CreateUserShipmentOrderLogic) CreateUserShipmentOrder(in *ops.CreateUserShipmentOrderRequest) (*ops.ShipmentOrder, error) {
	if in.TenantId == 0 || in.UserId == 0 {
		return nil, status.Error(codes.InvalidArgument, "tenant_id and user_id are required")
	}
	receiverName := strings.TrimSpace(in.ReceiverName)
	receiverPhone := strings.TrimSpace(in.ReceiverPhone)
	receiverAddress := strings.TrimSpace(in.ReceiverAddress)
	remark := strings.TrimSpace(in.Remark)
	if receiverName == "" || utf8.RuneCountInString(receiverName) > 64 ||
		receiverPhone == "" || utf8.RuneCountInString(receiverPhone) > 32 ||
		receiverAddress == "" || utf8.RuneCountInString(receiverAddress) > 255 ||
		utf8.RuneCountInString(remark) > 255 {
		return nil, status.Error(codes.InvalidArgument, "invalid receiver information")
	}
	if len(in.Items) == 0 || len(in.Items) > 100 {
		return nil, status.Error(codes.InvalidArgument, "shipment items are required")
	}
	orderNo, err := generateUserShipmentOrderNo()
	if err != nil {
		return nil, err
	}
	var orderID uint64
	err = l.svcCtx.DB.WithContext(l.ctx).Transaction(func(tx *gorm.DB) error {
		now := time.Now()
		res := tx.Exec(`INSERT INTO admin_shipment_orders
			(tenant_id, order_no, user_id, status, created_at, submitted_days, remark,
			 receiver_name, receiver_phone, receiver_address, logistics_company, tracking_no, updated_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, '', '', ?)`,
			in.TenantId, orderNo, in.UserId, ShipmentOrderStatusPendingShipment, now, 0, remark,
			receiverName, receiverPhone, receiverAddress, now)
		if res.Error != nil {
			return res.Error
		}
		var id struct {
			ID uint64 `gorm:"column:id"`
		}
		if err := tx.Raw(`SELECT id FROM admin_shipment_orders WHERE tenant_id=? AND order_no=?`,
			in.TenantId, orderNo).Scan(&id).Error; err != nil {
			return err
		}
		if id.ID == 0 {
			return fmt.Errorf("shipment order id not found after insert")
		}
		orderID = id.ID
		for _, item := range in.Items {
			quantity := item.Quantity
			if quantity == 0 {
				quantity = 1
			}
			name := strings.TrimSpace(item.ItemName)
			if name == "" || utf8.RuneCountInString(name) > 128 {
				return status.Error(codes.InvalidArgument, "invalid shipment item name")
			}
			if err := tx.Exec(`INSERT INTO admin_shipment_items
				(tenant_id, order_id, warehouse_item_id, box_id, item_name, image_url, quantity, created_at)
				VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
				in.TenantId, id.ID, item.WarehouseItemId, item.BoxId,
				name, strings.TrimSpace(item.ImageUrl), quantity, now).Error; err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		if _, ok := status.FromError(err); ok {
			return nil, err
		}
		return nil, err
	}
	return loadShipmentOrder(l.ctx, l.svcCtx, in.TenantId, orderID)
}
