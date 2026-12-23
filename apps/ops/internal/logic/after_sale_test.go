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

	"gorm.io/gorm/logger"
)

func TestUserAfterSaleFlow(t *testing.T) {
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
	now := time.Now().UnixNano()
	userID := uint64(991000 + now%100000)
	requestID := fmt.Sprintf("after-sale-recharge-%d", now)
	ledgerNo := fmt.Sprintf("ASL-%d", now)
	t.Cleanup(func() {
		_ = db.Exec(`DELETE FROM admin_refund_orders WHERE tenant_id=1 AND user_id=?`, userID).Error
		_ = db.Exec(`DELETE FROM gacha_assets.stored_value_refunds WHERE tenant_id=1 AND order_no=?`, requestID).Error
		_ = db.Exec(`DELETE FROM gacha_assets.wallet_ledgers WHERE tenant_id=1 AND request_id=?`, requestID).Error
	})
	if err := db.Exec(`INSERT INTO gacha_assets.wallet_ledgers
		(tenant_id, ledger_no, request_id, user_id, wallet_kind, amount_fen, direction, balance_after, biz_type, biz_id, created_at)
		VALUES (1, ?, ?, ?, 1, 5000, 1, 5000, 'mock_recharge', ?, NOW())`,
		ledgerNo, requestID, userID, requestID).Error; err != nil {
		t.Fatalf("seed wallet ledger: %v", err)
	}

	overview, err := NewGetUserAfterSalesLogic(ctx, svcCtx).GetUserAfterSales(&ops.GetUserAfterSalesRequest{
		TenantId: 1, UserId: userID,
	})
	if err != nil {
		t.Fatalf("get overview before: %v", err)
	}
	if len(overview.Orders) != 1 || overview.Orders[0].OrderNo != requestID || overview.Orders[0].AmountFen != 5000 {
		t.Fatalf("unexpected orders: %+v", overview.Orders)
	}
	if overview.Limits == nil || overview.Limits.RemainingCount != defaultAfterSaleLimitCount {
		t.Fatalf("unexpected limits: %+v", overview.Limits)
	}

	created, err := NewCreateUserAfterSaleLogic(ctx, svcCtx).CreateUserAfterSale(&ops.CreateUserAfterSaleRequest{
		TenantId: 1, UserId: userID, OrderNo: requestID, Reason: "测试退款",
	})
	if err != nil {
		t.Fatalf("create after sale: %v", err)
	}
	if created.Request == nil || created.Request.Status != RefundOrderStatusPending ||
		created.Request.AmountFen != 5000 || created.Request.OrderNo != requestID {
		t.Fatalf("unexpected created request: %+v", created.Request)
	}
	if _, err := NewCreateUserAfterSaleLogic(ctx, svcCtx).CreateUserAfterSale(&ops.CreateUserAfterSaleRequest{
		TenantId: 1, UserId: userID, OrderNo: requestID, Reason: "重复申请",
	}); err == nil {
		t.Fatalf("duplicate after sale should fail")
	}

	overview, err = NewGetUserAfterSalesLogic(ctx, svcCtx).GetUserAfterSales(&ops.GetUserAfterSalesRequest{
		TenantId: 1, UserId: userID,
	})
	if err != nil {
		t.Fatalf("get overview after: %v", err)
	}
	if len(overview.Requests) != 1 || overview.Requests[0].OrderNo != requestID ||
		overview.Limits.RemainingCount != defaultAfterSaleLimitCount-1 ||
		overview.Limits.RemainingAmountFen != defaultAfterSaleLimitFen-5000 {
		t.Fatalf("unexpected overview after: requests=%+v limits=%+v", overview.Requests, overview.Limits)
	}
	var meta struct {
		Source       string `gorm:"column:source"`
		BusinessType string `gorm:"column:business_type"`
		StoredStatus int32  `gorm:"column:stored_status"`
	}
	if err := db.Raw(`SELECT r.source, r.business_type, COALESCE(s.status, 0) AS stored_status
		FROM admin_refund_orders r
		LEFT JOIN gacha_assets.stored_value_refunds s ON s.tenant_id=r.tenant_id AND s.order_no=r.order_no
		WHERE r.tenant_id=1 AND r.order_no=? LIMIT 1`, requestID).Scan(&meta).Error; err != nil {
		t.Fatalf("load refund meta: %v", err)
	}
	if meta.Source != RefundSourceUser || meta.BusinessType != "mock_recharge" || meta.StoredStatus != 1 {
		t.Fatalf("unexpected refund meta: %+v", meta)
	}
	operated, err := NewOperateRefundOrderLogic(ctx, svcCtx).OperateRefundOrder(&ops.OperateRefundOrderRequest{
		TenantId: 1, Id: created.Request.Id, Action: 5, Remark: "不符合条件",
	})
	if err != nil {
		t.Fatalf("reject after sale: %v", err)
	}
	if operated == nil || operated.Status != RefundOrderStatusRejected || operated.Source != RefundSourceUser {
		t.Fatalf("unexpected rejected request: %+v", operated)
	}
	var storedStatus int32
	if err := db.Raw(`SELECT status FROM gacha_assets.stored_value_refunds
		WHERE tenant_id=1 AND order_no=? LIMIT 1`, requestID).Scan(&storedStatus).Error; err != nil {
		t.Fatalf("load stored refund: %v", err)
	}
	if storedStatus != 4 {
		t.Fatalf("stored refund status=%d want 4", storedStatus)
	}
}
