package worker

import (
	"context"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"lucky/apps/trade/internal/logic"
	"lucky/apps/trade/internal/store"
	"lucky/apps/trade/internal/svc"
	"lucky/apps/trade/trade"
	"lucky/pkg/utils/dbx"
	"lucky/pkg/utils/saga"
	"lucky/pkg/utils/tenantctx"

	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func openTradeSagaTest(t *testing.T) (*gorm.DB, *svc.ServiceContext, *fakeExpiryAssets, *fakeExpiryMarketing, *fakeExpiryGacha) {
	t.Helper()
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
	assets := &fakeExpiryAssets{}
	marketing := &fakeExpiryMarketing{}
	gacha := &fakeExpiryGacha{}
	svcCtx := &svc.ServiceContext{
		DB: db, Store: store.New(db),
		Assets: assets, Marketing: marketing, Gacha: gacha,
	}
	return db, svcCtx, assets, marketing, gacha
}

func cleanupTradeSagaOrder(t *testing.T, db *gorm.DB, requestID string, sagaTypes ...string) {
	t.Helper()
	t.Cleanup(func() {
		for _, sagaType := range sagaTypes {
			_ = db.Exec(`DELETE FROM saga_instances WHERE tenant_id=? AND saga_type=? AND saga_key=?`,
				1, sagaType, requestID).Error
		}
		_ = db.Exec(`DELETE FROM kernel_aggregate_events WHERE tenant_id=? AND aggregate_key=?`, 1, requestID).Error
		_ = db.Exec(`DELETE FROM kernel_aggregates WHERE tenant_id=? AND aggregate_key=?`, 1, requestID).Error
		_ = db.Where("tenant_id = ? AND request_id = ?", 1, requestID).Delete(&store.OrderStateLog{}).Error
		_ = db.Where("tenant_id = ? AND request_id = ?", 1, requestID).Delete(&store.Order{}).Error
	})
}

func TestCancelOrderUsesSaga(t *testing.T) {
	db, svcCtx, assets, marketing, gacha := openTradeSagaTest(t)
	ctx := tenantctx.WithTenant(context.Background(), 1)
	requestID := fmt.Sprintf("trade-saga-cancel-%d", time.Now().UnixNano())
	cleanupTradeSagaOrder(t, db, requestID, logic.SagaTypeOrderCancel)
	if _, err := svcCtx.Store.Create(ctx, requestID, "key-cancel", "hash-cancel", 1001, 1000001,
		store.ModeGashapon, 1, 100, 2, 0, false, "{}", "{}", strings.Repeat("c", 64), time.Now().Add(time.Hour)); err != nil {
		t.Fatalf("create order: %v", err)
	}
	if err := svcCtx.Store.SaveQuote(ctx, requestID, store.QuoteContext{
		QuoteToken: "quote-cancel", GrossFen: 100, PayableFen: 100, CashFen: 100,
	}); err != nil {
		t.Fatalf("save quote: %v", err)
	}
	resp, err := logic.NewCancelOrderLogic(ctx, svcCtx).CancelOrder(&trade.CancelOrderRequest{
		RequestId: requestID, Reason: "user cancel",
	})
	if err != nil || !resp.GetCanceled() {
		t.Fatalf("cancel order: resp=%+v err=%v", resp, err)
	}
	got, err := svcCtx.Store.Get(ctx, requestID)
	if err != nil {
		t.Fatalf("load order: %v", err)
	}
	if got.OrderStatus != store.OrderStatusClosed || got.PaymentStatus != store.PaymentStatusClosed {
		t.Fatalf("unexpected closed order: status=%d payment=%d", got.OrderStatus, got.PaymentStatus)
	}
	if len(assets.released) != 2 || len(marketing.released) != 1 || len(gacha.released) != 1 {
		t.Fatalf("unexpected releases assets=%v marketing=%v gacha=%v", assets.released, marketing.released, gacha.released)
	}
	var inst saga.Instance
	if err := db.Where("tenant_id=? AND saga_type=? AND saga_key=?", 1, logic.SagaTypeOrderCancel, requestID).
		First(&inst).Error; err != nil {
		t.Fatalf("load cancel saga: %v", err)
	}
	if inst.State != saga.StateCompleted || inst.StepIndex != 4 {
		t.Fatalf("unexpected cancel saga: %+v", inst)
	}
}

func TestWalletSettlementUsesSaga(t *testing.T) {
	db, svcCtx, assets, marketing, _ := openTradeSagaTest(t)
	ctx := tenantctx.WithTenant(context.Background(), 1)
	requestID := fmt.Sprintf("trade-saga-settle-%d", time.Now().UnixNano())
	cleanupTradeSagaOrder(t, db, requestID, logic.SagaTypeOrderSettle)
	if _, err := svcCtx.Store.Create(ctx, requestID, "key-settle", "hash-settle", 1001, 1000001,
		store.ModeGashapon, 1, 100, 1, 0, false, "{}", "{}", strings.Repeat("s", 64), time.Now().Add(time.Hour)); err != nil {
		t.Fatalf("create order: %v", err)
	}
	if err := svcCtx.Store.SaveQuote(ctx, requestID, store.QuoteContext{
		QuoteToken: "quote-settle", GrossFen: 100, PayableFen: 100, CashFen: 100,
	}); err != nil {
		t.Fatalf("save quote: %v", err)
	}
	order, err := svcCtx.Store.Get(ctx, requestID)
	if err != nil {
		t.Fatalf("load order: %v", err)
	}
	inst, err := logic.RunWalletSettlementSaga(ctx, svcCtx, order)
	if err != nil {
		t.Fatalf("settle saga: %v", err)
	}
	if inst == nil || inst.State != saga.StateCompleted || inst.StepIndex != 4 {
		t.Fatalf("unexpected settlement saga: %+v", inst)
	}
	got, err := svcCtx.Store.Get(ctx, requestID)
	if err != nil {
		t.Fatalf("reload order: %v", err)
	}
	if got.OrderStatus != store.OrderStatusGranted || got.PaymentStatus != store.PaymentStatusPaid {
		t.Fatalf("unexpected settled order: status=%d payment=%d", got.OrderStatus, got.PaymentStatus)
	}
	if len(assets.captured) != 1 || assets.captured[0] != requestID {
		t.Fatalf("unexpected captures: %v", assets.captured)
	}
	if len(marketing.committed) != 1 || marketing.committed[0] != "quote-settle" {
		t.Fatalf("unexpected quote commits: %v", marketing.committed)
	}
}

func TestPaidOrderSettlementUsesSagaWithoutHolds(t *testing.T) {
	db, svcCtx, assets, marketing, _ := openTradeSagaTest(t)
	ctx := tenantctx.WithTenant(context.Background(), 1)
	requestID := fmt.Sprintf("trade-saga-paid-settle-%d", time.Now().UnixNano())
	cleanupTradeSagaOrder(t, db, requestID, logic.SagaTypeOrderSettle)
	if _, err := svcCtx.Store.Create(ctx, requestID, "key-paid-settle", "hash-paid-settle", 1001, 1000001,
		store.ModeGashapon, 1, 100, 2, 0, false, "{}", "{}", strings.Repeat("p", 64), time.Now().Add(time.Hour)); err != nil {
		t.Fatalf("create order: %v", err)
	}
	if err := svcCtx.Store.SaveQuote(ctx, requestID, store.QuoteContext{
		QuoteToken: "quote-paid-settle", GrossFen: 100, PayableFen: 100, CashFen: 100,
	}); err != nil {
		t.Fatalf("save quote: %v", err)
	}
	if _, err := svcCtx.Store.MarkPaying(ctx, requestID, 100, "pay-paid-settle"); err != nil {
		t.Fatalf("mark paying: %v", err)
	}
	if err := svcCtx.Store.Update(ctx, requestID, 100, store.PaymentStatusPaid, store.OrderStatusDrawn, "pay-paid-settle"); err != nil {
		t.Fatalf("mark drawn: %v", err)
	}
	order, err := svcCtx.Store.Get(ctx, requestID)
	if err != nil {
		t.Fatalf("load drawn order: %v", err)
	}
	inst, err := logic.RunPaidOrderSettlementSaga(ctx, svcCtx, order, "external payment granted")
	if err != nil {
		t.Fatalf("paid settlement saga: %v", err)
	}
	if inst == nil || inst.State != saga.StateCompleted || inst.StepIndex != 4 {
		t.Fatalf("unexpected paid settlement saga: %+v", inst)
	}
	got, err := svcCtx.Store.Get(ctx, requestID)
	if err != nil {
		t.Fatalf("reload granted order: %v", err)
	}
	if got.OrderStatus != store.OrderStatusGranted || got.PaymentStatus != store.PaymentStatusPaid {
		t.Fatalf("unexpected granted order: status=%d payment=%d", got.OrderStatus, got.PaymentStatus)
	}
	if len(assets.captured) != 0 {
		t.Fatalf("external paid settlement must not capture wallet holds: %v", assets.captured)
	}
	if len(marketing.committed) != 1 || marketing.committed[0] != "quote-paid-settle" {
		t.Fatalf("unexpected quote commits: %v", marketing.committed)
	}
}

func TestPaidFailureCompensationUsesSaga(t *testing.T) {
	db, svcCtx, assets, marketing, gacha := openTradeSagaTest(t)
	ctx := tenantctx.WithTenant(context.Background(), 1)
	requestID := fmt.Sprintf("trade-saga-refund-%d", time.Now().UnixNano())
	cleanupTradeSagaOrder(t, db, requestID, logic.SagaTypePaidRefund)
	order, err := svcCtx.Store.Create(ctx, requestID, "key-refund", "hash-refund", 1001, 1000001,
		store.ModeGashapon, 1, 100, 2, 0, false, "{}", "{}", strings.Repeat("r", 64), time.Now().Add(time.Hour))
	if err != nil {
		t.Fatalf("create order: %v", err)
	}
	if err := svcCtx.Store.SaveQuote(ctx, requestID, store.QuoteContext{
		QuoteToken: "quote-refund", GrossFen: 100, PayableFen: 100, CashFen: 100,
	}); err != nil {
		t.Fatalf("save quote: %v", err)
	}
	order, err = svcCtx.Store.Get(ctx, requestID)
	if err != nil {
		t.Fatalf("reload order: %v", err)
	}
	if _, err := svcCtx.Store.MarkPaying(ctx, requestID, order.AmountFen, "pay-refund"); err != nil {
		t.Fatalf("mark paying: %v", err)
	}
	order, err = svcCtx.Store.Get(ctx, requestID)
	if err != nil {
		t.Fatalf("reload paying order: %v", err)
	}
	inst, err := logic.CompensatePaidFailure(ctx, svcCtx, order, "gashapon draw failed after payment")
	if err != nil {
		t.Fatalf("compensate paid failure: %v", err)
	}
	if inst == nil || inst.State != saga.StateCompleted || inst.StepIndex != 4 {
		t.Fatalf("unexpected paid refund saga: %+v", inst)
	}
	got, err := svcCtx.Store.Get(ctx, requestID)
	if err != nil {
		t.Fatalf("load refunded order: %v", err)
	}
	if got.OrderStatus != store.OrderStatusRefunded || got.PaymentStatus != store.PaymentStatusRefunded {
		t.Fatalf("unexpected refunded order: status=%d payment=%d", got.OrderStatus, got.PaymentStatus)
	}
	if len(assets.refunds) != 1 || assets.refunds[0].GetAmountFen() != 100 || assets.refunds[0].GetPaymentId() != "pay-refund" {
		t.Fatalf("unexpected refund calls: %+v", assets.refunds)
	}
	if len(marketing.released) != 1 || len(gacha.released) != 1 {
		t.Fatalf("unexpected releases marketing=%v gacha=%v", marketing.released, gacha.released)
	}
}
