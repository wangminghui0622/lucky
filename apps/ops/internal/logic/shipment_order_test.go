package logic

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"lucky/apps/ops/internal/svc"
	"lucky/apps/ops/ops"
	"lucky/pkg/utils/dbx"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"gorm.io/gorm/logger"
)

func TestUserShipmentOrderLifecycle(t *testing.T) {
	dsn := os.Getenv("LUCKY_TEST_MYSQL_DSN")
	if dsn == "" {
		t.Skip("LUCKY_TEST_MYSQL_DSN not set")
	}
	db, err := dbx.Open(dbx.Config{
		DataSource:             dsn,
		MaxOpenConns:           10,
		MaxIdleConns:           5,
		ConnMaxLifetimeSeconds: 300,
	})
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	db.Logger = logger.Default.LogMode(logger.Silent)
	svcCtx := &svc.ServiceContext{DB: db}
	ctx := context.Background()
	userID := uint64(990000 + time.Now().UnixNano()%100000)
	t.Cleanup(func() {
		_ = db.Exec(`DELETE FROM admin_shipment_items WHERE tenant_id=1 AND order_id IN (SELECT id FROM admin_shipment_orders WHERE tenant_id=1 AND user_id=?)`, userID).Error
		_ = db.Exec(`DELETE FROM admin_shipment_orders WHERE tenant_id=1 AND user_id=?`, userID).Error
	})
	created, err := NewCreateUserShipmentOrderLogic(ctx, svcCtx).CreateUserShipmentOrder(&ops.CreateUserShipmentOrderRequest{
		TenantId: 1, UserId: userID, ReceiverName: "tester", ReceiverPhone: "13800000000",
		ReceiverAddress: "Shanghai", Remark: "test",
		Items: []*ops.CreateUserShipmentOrderItem{
			{WarehouseItemId: 11, BoxId: 1000001, ItemName: "商品A", ImageUrl: "https://example/a.png", Quantity: 1},
		},
	})
	if err != nil {
		t.Fatalf("create user shipment: %v", err)
	}
	if created.Status != ShipmentOrderStatusPendingShipment || len(created.OrderNo) != 20 {
		t.Fatalf("unexpected created shipment: %+v", created)
	}
	listHidden, err := NewListUserShipmentOrdersLogic(ctx, svcCtx).ListUserShipmentOrders(&ops.ListUserShipmentOrdersRequest{
		TenantId: 1, UserId: userID, Page: 1, PageSize: 10,
	})
	if err != nil || len(listHidden.Items) != 0 {
		t.Fatalf("status 3 order must be hidden from user list: reply=%+v err=%v", listHidden, err)
	}
	if _, err := NewPrepareShipmentOrderLogic(ctx, svcCtx).PrepareShipmentOrder(&ops.PrepareShipmentOrderRequest{
		TenantId: 1, Id: created.Id,
	}); err != nil {
		t.Fatalf("prepare: %v", err)
	}
	listVisible, err := NewListUserShipmentOrdersLogic(ctx, svcCtx).ListUserShipmentOrders(&ops.ListUserShipmentOrdersRequest{
		TenantId: 1, UserId: userID, Status: ShipmentOrderStatusPreparing, Page: 1, PageSize: 10,
	})
	if err != nil || len(listVisible.Items) != 1 || listVisible.Items[0].OrderNo != created.OrderNo {
		t.Fatalf("preparing order should be visible in user list: reply=%+v err=%v", listVisible, err)
	}
	if _, err := NewShipShipmentOrderLogic(ctx, svcCtx).ShipShipmentOrder(&ops.ShipShipmentOrderRequest{
		TenantId: 1, Id: created.Id, LogisticsCompany: "顺丰速运", TrackingNo: "SF123",
	}); err != nil {
		t.Fatalf("ship: %v", err)
	}
	got, err := NewGetUserShipmentOrderLogic(ctx, svcCtx).GetUserShipmentOrder(&ops.GetUserShipmentOrderRequest{
		TenantId: 1, UserId: userID, OrderNo: created.OrderNo,
	})
	if err != nil || got.Status != ShipmentOrderStatusPendingReceipt || got.LogisticsCompany != "顺丰速运" {
		t.Fatalf("unexpected user order after ship: order=%+v err=%v", got, err)
	}
	received, err := NewReceiveUserShipmentOrderLogic(ctx, svcCtx).ReceiveUserShipmentOrder(&ops.ReceiveUserShipmentOrderRequest{
		TenantId: 1, UserId: userID, OrderNo: created.OrderNo,
	})
	if err != nil || received.Status != ShipmentOrderStatusCompleted || received.CompletedAtUnixMillis <= 0 {
		t.Fatalf("receive: order=%+v err=%v", received, err)
	}
	if _, err := NewCancelUserShipmentOrderLogic(ctx, svcCtx).CancelUserShipmentOrder(&ops.CancelUserShipmentOrderRequest{
		TenantId: 1, UserId: userID, OrderNo: created.OrderNo,
	}); status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("cancel received order err=%v, want FailedPrecondition", err)
	}
	// 待备货订单可以由用户取消为状态 7，并出现在用户列表中。
	second, err := NewCreateUserShipmentOrderLogic(ctx, svcCtx).CreateUserShipmentOrder(&ops.CreateUserShipmentOrderRequest{
		TenantId: 1, UserId: userID, ReceiverName: "tester", ReceiverPhone: "13800000000",
		ReceiverAddress: "Shanghai",
		Items: []*ops.CreateUserShipmentOrderItem{
			{WarehouseItemId: 12, BoxId: 1000001, ItemName: "商品B", Quantity: 1},
		},
	})
	if err != nil {
		t.Fatalf("create second shipment: %v", err)
	}
	canceled, err := NewCancelUserShipmentOrderLogic(ctx, svcCtx).CancelUserShipmentOrder(&ops.CancelUserShipmentOrderRequest{
		TenantId: 1, UserId: userID, OrderNo: second.OrderNo,
	})
	if err != nil || canceled.Status != ShipmentOrderStatusUserClosed {
		t.Fatalf("cancel pending shipment: order=%+v err=%v", canceled, err)
	}
}

func TestShipmentOrderPrepareAndShip(t *testing.T) {
	dsn := os.Getenv("LUCKY_TEST_MYSQL_DSN")
	if dsn == "" {
		t.Skip("LUCKY_TEST_MYSQL_DSN not set")
	}
	db, err := dbx.Open(dbx.Config{
		DataSource:             dsn,
		MaxOpenConns:           10,
		MaxIdleConns:           5,
		ConnMaxLifetimeSeconds: 300,
	})
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	db.Logger = logger.Default.LogMode(logger.Silent)
	svcCtx := &svc.ServiceContext{DB: db}
	ctx := context.Background()
	orderNo := fmt.Sprintf("FH%018d", time.Now().UnixNano()%1_000_000_000_000_000_000)
	var id uint64
	t.Cleanup(func() {
		_ = db.Exec(`DELETE FROM admin_shipment_orders WHERE tenant_id=1 AND order_no=?`, orderNo).Error
	})
	if err := db.Exec(`INSERT INTO admin_shipment_orders
		(tenant_id, order_no, user_id, status, created_at, submitted_days, remark, receiver_name, receiver_phone, receiver_address, logistics_company, tracking_no, updated_at)
		VALUES (1, ?, 1001, ?, NOW(), 3, 'test', 'tester', '13800000000', 'address', '', '', NOW())`,
		orderNo, ShipmentOrderStatusPendingShipment).Error; err != nil {
		t.Fatalf("insert shipment order: %v", err)
	}
	if err := db.Raw(`SELECT id FROM admin_shipment_orders WHERE tenant_id=1 AND order_no=?`, orderNo).Scan(&id).Error; err != nil {
		t.Fatalf("load shipment id: %v", err)
	}
	prepared, err := NewPrepareShipmentOrderLogic(ctx, svcCtx).PrepareShipmentOrder(&ops.PrepareShipmentOrderRequest{TenantId: 1, Id: id})
	if err != nil {
		t.Fatalf("prepare: %v", err)
	}
	if prepared.Status != ShipmentOrderStatusPreparing {
		t.Fatalf("prepared status=%d, want %d", prepared.Status, ShipmentOrderStatusPreparing)
	}
	if again, err := NewPrepareShipmentOrderLogic(ctx, svcCtx).PrepareShipmentOrder(&ops.PrepareShipmentOrderRequest{TenantId: 1, Id: id}); err != nil || again.Status != ShipmentOrderStatusPreparing {
		t.Fatalf("prepare idempotent: order=%+v err=%v", again, err)
	}
	shipped, err := NewShipShipmentOrderLogic(ctx, svcCtx).ShipShipmentOrder(&ops.ShipShipmentOrderRequest{
		TenantId: 1, Id: id, LogisticsCompany: "顺丰速运", TrackingNo: "SF123456789",
	})
	if err != nil {
		t.Fatalf("ship: %v", err)
	}
	if shipped.Status != ShipmentOrderStatusPendingReceipt || shipped.LogisticsCompany != "顺丰速运" ||
		shipped.TrackingNo != "SF123456789" || shipped.ShippedAtUnixMillis <= 0 {
		t.Fatalf("unexpected shipped order: %+v", shipped)
	}
	if _, err := NewPrepareShipmentOrderLogic(ctx, svcCtx).PrepareShipmentOrder(&ops.PrepareShipmentOrderRequest{TenantId: 1, Id: id}); status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("prepare after ship err=%v, want FailedPrecondition", err)
	}
	if _, err := NewShipShipmentOrderLogic(ctx, svcCtx).ShipShipmentOrder(&ops.ShipShipmentOrderRequest{
		TenantId: 1, Id: id, LogisticsCompany: "顺丰速运", TrackingNo: "SF123456789",
	}); status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("ship again err=%v, want FailedPrecondition", err)
	}
	pending, err := NewListShipmentOrdersLogic(ctx, svcCtx).ListShipmentOrders(&ops.ListShipmentOrdersRequest{
		TenantId: 1, Keyword: orderNo, PendingOnly: true, Page: 1, PageSize: 10,
	})
	if err != nil || len(pending.Items) != 0 {
		t.Fatalf("shipped order should not be in pending list: reply=%+v err=%v", pending, err)
	}
	shippedList, err := NewListShipmentOrdersLogic(ctx, svcCtx).ListShipmentOrders(&ops.ListShipmentOrdersRequest{
		TenantId: 1, Keyword: orderNo, ShippedOnly: true, Page: 1, PageSize: 10,
	})
	if err != nil || len(shippedList.Items) != 1 || shippedList.Items[0].Status != ShipmentOrderStatusPendingReceipt {
		t.Fatalf("unexpected shipped list: reply=%+v err=%v", shippedList, err)
	}
}
