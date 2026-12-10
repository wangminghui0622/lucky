package store

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"lucky/pkg/utils/dbx"
	"lucky/pkg/utils/tenantctx"

	"gorm.io/gorm/logger"
)

func testStore(t *testing.T) *Store {
	t.Helper()
	dsn := os.Getenv("LUCKY_TEST_MYSQL_DSN")
	if dsn == "" {
		t.Skip("LUCKY_TEST_MYSQL_DSN not set")
	}
	db, err := dbx.Open(dbx.Config{
		DataSource:             dsn,
		MaxOpenConns:           20,
		MaxIdleConns:           10,
		ConnMaxLifetimeSeconds: 300,
	})
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	db.Logger = logger.Default.LogMode(logger.Silent)
	return New(db)
}

func TestStoreOrderLifecycle(t *testing.T) {
	s := testStore(t)
	ctx := tenantctx.WithTenant(context.Background(), 1)
	requestID := fmt.Sprintf("trade-store-test-%d", time.Now().UnixNano())
	seed := strings.Repeat("a", 64)
	t.Cleanup(func() {
		_ = s.db.Where("tenant_id = ? AND request_id = ?", 1, requestID).Delete(&OrderStateLog{}).Error
		_ = s.db.Where("tenant_id = ? AND request_id = ?", 1, requestID).Delete(&Order{}).Error
	})

	order, err := s.Create(ctx, requestID, "key-1", "hash-1", 1001, 1000001, 1, 1, 100, 1, 0, false, "{}", "{}", seed, time.Now().Add(time.Hour))
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if order.ID <= 0 || order.TenantID != 1 || order.RequestID != requestID || order.EngineSeed != seed {
		t.Fatalf("unexpected created order: %+v", order)
	}
	if order.CreatedAt.IsZero() || order.UpdatedAt.IsZero() {
		t.Fatalf("timestamps not populated: %+v", order)
	}

	got, err := s.Get(ctx, requestID)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if got.OrderStatus != 0 || got.PaymentStatus != 0 {
		t.Fatalf("unexpected initial status: %+v", got)
	}

	ok, err := s.MarkPaying(ctx, requestID, 100, "pay-1")
	if err != nil || !ok {
		t.Fatalf("mark paying: ok=%v err=%v", ok, err)
	}
	got, err = s.Get(ctx, requestID)
	if err != nil {
		t.Fatalf("get after paying: %v", err)
	}
	if got.OrderStatus != 2 || got.PaymentStatus != 1 || got.PaymentID != "pay-1" {
		t.Fatalf("unexpected paying order: %+v", got)
	}

	ok, err = s.MarkPaying(ctx, requestID, 100, "pay-1")
	if err != nil || ok {
		t.Fatalf("mark paying should be idempotent: ok=%v err=%v", ok, err)
	}

	if err := s.Grant(ctx, requestID, 100, 2); err != nil {
		t.Fatalf("grant: %v", err)
	}
	got, err = s.Get(ctx, requestID)
	if err != nil {
		t.Fatalf("get after grant: %v", err)
	}
	if got.OrderStatus != 5 || got.PaymentStatus != 2 {
		t.Fatalf("unexpected granted order: %+v", got)
	}

	if err := s.AddLog(ctx, requestID, 2, 5, "test log"); err != nil {
		t.Fatalf("add log: %v", err)
	}
	var logs int64
	if err := s.db.Model(&OrderStateLog{}).Where("tenant_id = ? AND request_id = ?", 1, requestID).Count(&logs).Error; err != nil {
		t.Fatalf("count logs: %v", err)
	}
	if logs != 2 {
		t.Fatalf("expected 2 state logs, got %d", logs)
	}
}

func TestStoreRejectsInvalidOrderTransition(t *testing.T) {
	s := testStore(t)
	ctx := tenantctx.WithTenant(context.Background(), 1)
	requestID := fmt.Sprintf("trade-store-invalid-%d", time.Now().UnixNano())
	t.Cleanup(func() {
		_ = s.db.Where("tenant_id = ? AND request_id = ?", 1, requestID).Delete(&OrderStateLog{}).Error
		_ = s.db.Where("tenant_id = ? AND request_id = ?", 1, requestID).Delete(&Order{}).Error
	})

	if _, err := s.Create(ctx, requestID, "key-invalid", "hash-invalid", 1003, 1000001, 1, 1, 100, 1, 0, false, "{}", "{}", strings.Repeat("c", 64), time.Now().Add(time.Hour)); err != nil {
		t.Fatalf("create: %v", err)
	}
	if err := s.Fail(ctx, requestID, 100, OrderStatusCreated, "test failure"); err != nil {
		t.Fatalf("fail: %v", err)
	}
	if err := s.Grant(ctx, requestID, 100, OrderStatusFailed); !errors.Is(err, ErrInvalidTransition) {
		t.Fatalf("grant from failed should be invalid, got %v", err)
	}
	if err := s.Update(ctx, requestID, 100, PaymentStatusPaid, OrderStatusGranted, ""); !errors.Is(err, ErrInvalidTransition) {
		t.Fatalf("update from failed to granted should be invalid, got %v", err)
	}
	got, err := s.Get(ctx, requestID)
	if err != nil {
		t.Fatalf("get after invalid transitions: %v", err)
	}
	if got.OrderStatus != OrderStatusFailed {
		t.Fatalf("invalid transition changed status: %+v", got)
	}
}

func TestStoreFailOrder(t *testing.T) {
	s := testStore(t)
	ctx := tenantctx.WithTenant(context.Background(), 1)
	requestID := fmt.Sprintf("trade-store-fail-%d", time.Now().UnixNano())
	t.Cleanup(func() {
		_ = s.db.Where("tenant_id = ? AND request_id = ?", 1, requestID).Delete(&OrderStateLog{}).Error
		_ = s.db.Where("tenant_id = ? AND request_id = ?", 1, requestID).Delete(&Order{}).Error
	})

	if _, err := s.Create(ctx, requestID, "key-2", "hash-2", 1002, 1000001, 1, 1, 100, 1, 0, false, "{}", "{}", strings.Repeat("b", 64), time.Now().Add(time.Hour)); err != nil {
		t.Fatalf("create: %v", err)
	}
	if err := s.Fail(ctx, requestID, 100, 0, "test failure"); err != nil {
		t.Fatalf("fail: %v", err)
	}
	got, err := s.Get(ctx, requestID)
	if err != nil {
		t.Fatalf("get after fail: %v", err)
	}
	if got.OrderStatus != 9 || got.PaymentStatus != 0 {
		t.Fatalf("unexpected failed order: %+v", got)
	}
}
