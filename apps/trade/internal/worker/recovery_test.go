package worker

import (
	"context"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"lucky/apps/trade/internal/store"
	"lucky/apps/trade/internal/svc"
	"lucky/pkg/utils/dbx"
	"lucky/pkg/utils/tenantctx"

	"gorm.io/gorm/logger"
)

func TestListRecoverableWalletOrdersIncludesDrawn(t *testing.T) {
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
	svcCtx := &svc.ServiceContext{DB: db, Store: store.New(db)}
	ctx := tenantctx.WithTenant(context.Background(), 1)
	now := time.Now().UnixNano()
	ids := map[string]string{
		"drawn_zero_cash": fmt.Sprintf("trade-recover-drawn-zero-%d", now),
		"drawn_paid":      fmt.Sprintf("trade-recover-drawn-paid-%d", now),
		"granted":         fmt.Sprintf("trade-recover-granted-%d", now),
		"created_wallet":  fmt.Sprintf("trade-recover-created-wallet-%d", now),
	}
	t.Cleanup(func() {
		for _, requestID := range ids {
			_ = db.Exec(`DELETE FROM kernel_aggregate_events WHERE tenant_id=1 AND aggregate_key=?`, requestID).Error
			_ = db.Exec(`DELETE FROM kernel_aggregates WHERE tenant_id=1 AND aggregate_key=?`, requestID).Error
			_ = db.Where("tenant_id = ? AND request_id = ?", 1, requestID).Delete(&store.OrderStateLog{}).Error
			_ = db.Where("tenant_id = ? AND request_id = ?", 1, requestID).Delete(&store.Order{}).Error
		}
	})
	create := func(requestID string, method, cash int64) {
		if _, err := svcCtx.Store.Create(ctx, requestID, "key-"+requestID, "hash-"+requestID, 1001, 1000001,
			store.ModeGashapon, 1, 100, int32(method), 0, false, "{}", "{}",
			strings.Repeat("r", 64), time.Now().Add(time.Hour)); err != nil {
			t.Fatalf("create %s: %v", requestID, err)
		}
		if err := db.Exec(`UPDATE orders SET order_status=?, payment_status=?, payment_method=?, cash_fen=?, payment_id=?,
			updated_at=DATE_SUB(NOW(), INTERVAL 10 MINUTE) WHERE tenant_id=1 AND request_id=?`,
			store.OrderStatusDrawn, store.PaymentStatusPaid, method, cash, "", requestID).Error; err != nil {
			t.Fatalf("prepare %s: %v", requestID, err)
		}
	}
	create(ids["drawn_zero_cash"], 2, 0) // 外部零现金订单：DRAWN 但 payment_method != WALLET 且 cash_fen=0、payment_id='' 应恢复
	create(ids["drawn_paid"], 2, 100)    // 普通外部支付订单由 recoverExternalOrders 处理，不应混入
	create(ids["granted"], 2, 0)
	if err := db.Exec(`UPDATE orders SET order_status=? WHERE tenant_id=1 AND request_id=?`,
		store.OrderStatusGranted, ids["granted"]).Error; err != nil {
		t.Fatalf("mark granted: %v", err)
	}
	create(ids["created_wallet"], 1, 100)
	if err := db.Exec(`UPDATE orders SET order_status=?, updated_at=DATE_SUB(NOW(), INTERVAL 10 MINUTE)
		WHERE tenant_id=1 AND request_id=?`,
		store.OrderStatusCreated, ids["created_wallet"]).Error; err != nil {
		t.Fatalf("mark created wallet: %v", err)
	}
	orders, err := listRecoverableWalletOrders(ctx, db, 100)
	if err != nil {
		t.Fatalf("list recoverable wallet orders: %v", err)
	}
	got := map[string]bool{}
	for _, order := range orders {
		got[order.RequestID] = true
	}
	if !got[ids["drawn_zero_cash"]] {
		t.Fatalf("expected zero-cash drawn order in recovery list: %+v", got)
	}
	if !got[ids["created_wallet"]] {
		t.Fatalf("expected created wallet order in recovery list: %+v", got)
	}
	if got[ids["drawn_paid"]] || got[ids["granted"]] {
		t.Fatalf("unexpected orders in recovery list: %+v", got)
	}
}
