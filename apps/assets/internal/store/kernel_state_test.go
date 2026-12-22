package store

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"lucky/pkg/utils/dbx"
	"lucky/pkg/utils/tenantctx"

	"gorm.io/gorm/logger"
)

func openAssetsTestStore(t *testing.T) *Store {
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
	return New(db)
}

func TestWalletHoldKernelTransitions(t *testing.T) {
	s := openAssetsTestStore(t)
	ctx := tenantctx.WithTenant(context.Background(), 1)
	now := time.Now().UnixNano()
	userID := int64(981001)
	holdID := fmt.Sprintf("assets-hold-kernel-%d", now)
	holdID2 := fmt.Sprintf("assets-hold-kernel-release-%d", now)
	creditID := fmt.Sprintf("assets-hold-credit-%d", now)
	t.Cleanup(func() {
		for _, key := range []string{holdID, holdID2} {
			_ = s.db.Exec(`DELETE FROM kernel_aggregate_events WHERE tenant_id=1 AND aggregate_type=? AND aggregate_key=?`,
				WalletHoldAggregateType, key).Error
			_ = s.db.Exec(`DELETE FROM kernel_aggregates WHERE tenant_id=1 AND aggregate_type=? AND aggregate_key=?`,
				WalletHoldAggregateType, key).Error
			_ = s.db.Exec(`DELETE FROM wallet_holds WHERE tenant_id=1 AND request_id=?`, key).Error
		}
		eventKey := "wallet.credit:" + creditID
		_ = s.db.Exec(`DELETE FROM kernel_effects WHERE tenant_id=1 AND aggregate_key=?`, eventKey).Error
		_ = s.db.Exec(`DELETE FROM kernel_aggregates WHERE tenant_id=1 AND aggregate_type='outbox.event' AND aggregate_key=?`, eventKey).Error
		_ = s.db.Exec(`DELETE FROM wallet_ledgers WHERE tenant_id=1 AND user_id=?`, userID).Error
		_ = s.db.Exec(`DELETE FROM wallet_accounts WHERE tenant_id=1 AND user_id=?`, userID).Error
	})
	if err := s.Credit(ctx, creditID, userID, WalletKindCash, 1000, "test", creditID); err != nil {
		t.Fatalf("credit: %v", err)
	}
	if _, err := s.Hold(ctx, holdID, userID, WalletKindCash, 300, "test", holdID); err != nil {
		t.Fatalf("hold: %v", err)
	}
	if err := s.CaptureHold(ctx, holdID, "pay-hold-1"); err != nil {
		t.Fatalf("capture hold: %v", err)
	}
	if err := s.CaptureHold(ctx, holdID, "pay-hold-1"); err != nil {
		t.Fatalf("capture idempotent: %v", err)
	}
	state, version, events := loadAssetKernelState(t, s, WalletHoldAggregateType, holdID)
	if state != HoldStatusCaptured || version != 1 || events != 1 {
		t.Fatalf("unexpected captured hold kernel state=%d version=%d events=%d", state, version, events)
	}

	if _, err := s.Hold(ctx, holdID2, userID, WalletKindCash, 200, "test", holdID2); err != nil {
		t.Fatalf("hold 2: %v", err)
	}
	if err := s.ReleaseHold(ctx, holdID2, "cancel"); err != nil {
		t.Fatalf("release hold: %v", err)
	}
	if err := s.ReleaseHold(ctx, holdID2, "cancel"); err != nil {
		t.Fatalf("release idempotent: %v", err)
	}
	state, version, events = loadAssetKernelState(t, s, WalletHoldAggregateType, holdID2)
	if state != HoldStatusReleased || version != 1 || events != 1 {
		t.Fatalf("unexpected released hold kernel state=%d version=%d events=%d", state, version, events)
	}
}

func TestPaymentOrderKernelTransitions(t *testing.T) {
	s := openAssetsTestStore(t)
	ctx := tenantctx.WithTenant(context.Background(), 1)
	now := time.Now().UnixNano()
	userID := int64(981002)
	paymentID := fmt.Sprintf("assets-pay-kernel-%d", now)
	refundID := fmt.Sprintf("assets-refund-kernel-%d", now)
	t.Cleanup(func() {
		_ = s.db.Exec(`DELETE FROM kernel_aggregate_events WHERE tenant_id=1 AND aggregate_type=? AND aggregate_key=?`,
			PaymentOrderAggregateType, paymentID).Error
		_ = s.db.Exec(`DELETE FROM kernel_aggregates WHERE tenant_id=1 AND aggregate_type=? AND aggregate_key=?`,
			PaymentOrderAggregateType, paymentID).Error
		_ = s.db.Exec(`DELETE FROM payment_callbacks WHERE tenant_id=1 AND request_id=?`, paymentID).Error
		_ = s.db.Exec(`DELETE FROM refunds WHERE tenant_id=1 AND request_id=?`, refundID).Error
		_ = s.db.Exec(`DELETE FROM payment_orders WHERE tenant_id=1 AND request_id=?`, paymentID).Error
		for _, key := range []string{
			"payment:" + paymentID + ":created",
			"payment:" + paymentID + ":paid",
			"payment.refunded:" + refundID,
		} {
			_ = s.db.Exec(`DELETE FROM kernel_effects WHERE tenant_id=1 AND aggregate_key=?`, key).Error
			_ = s.db.Exec(`DELETE FROM kernel_aggregates WHERE tenant_id=1 AND aggregate_type='outbox.event' AND aggregate_key=?`, key).Error
		}
	})
	if _, err := s.CreatePayment(ctx, paymentID, userID, 500, 2, "subject", "alipay", paymentID, "", "{}", "{}", time.Now().Add(time.Hour)); err != nil {
		t.Fatalf("create payment: %v", err)
	}
	if _, err := s.MarkPaymentPaid(ctx, "alipay", paymentID, paymentID, "evt-paid", "{}"); err != nil {
		t.Fatalf("mark paid: %v", err)
	}
	if _, err := s.MarkPaymentPaid(ctx, "alipay", paymentID, paymentID, "evt-paid", "{}"); err != nil {
		t.Fatalf("mark paid idempotent: %v", err)
	}
	state, version, events := loadAssetKernelState(t, s, PaymentOrderAggregateType, paymentID)
	if state != PaymentOrderPaid || version != 1 || events != 1 {
		t.Fatalf("unexpected paid payment kernel state=%d version=%d events=%d", state, version, events)
	}
	if _, err := s.Refund(ctx, refundID, paymentID, 500, "refund", "provider-refund"); err != nil {
		t.Fatalf("refund: %v", err)
	}
	if _, err := s.Refund(ctx, refundID, paymentID, 500, "refund", "provider-refund"); err != nil {
		t.Fatalf("refund idempotent: %v", err)
	}
	state, version, events = loadAssetKernelState(t, s, PaymentOrderAggregateType, paymentID)
	if state != PaymentOrderRefunded || version != 2 || events != 2 {
		t.Fatalf("unexpected refunded payment kernel state=%d version=%d events=%d", state, version, events)
	}
}

func loadAssetKernelState(t *testing.T, s *Store, aggregateType, key string) (int32, int64, int64) {
	t.Helper()
	var row struct {
		State   int32
		Version int64
	}
	if err := s.db.Raw(`SELECT state, version FROM kernel_aggregates
		WHERE tenant_id=1 AND aggregate_type=? AND aggregate_key=?`, aggregateType, key).Scan(&row).Error; err != nil {
		t.Fatalf("load kernel aggregate: %v", err)
	}
	var events int64
	if err := s.db.Raw(`SELECT COUNT(*) FROM kernel_aggregate_events
		WHERE tenant_id=1 AND aggregate_type=? AND aggregate_key=?`, aggregateType, key).Scan(&events).Error; err != nil {
		t.Fatalf("count kernel events: %v", err)
	}
	return row.State, row.Version, events
}
