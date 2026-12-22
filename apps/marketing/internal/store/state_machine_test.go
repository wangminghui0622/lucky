package store

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"testing"
	"time"

	"lucky/pkg/utils/dbx"
	"lucky/pkg/utils/tenantctx"

	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func openMarketingStateDB(t *testing.T) *gorm.DB {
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
	return db
}

func TestMarketingCouponAndEntitlementKernelTransitions(t *testing.T) {
	db := openMarketingStateDB(t)
	state := NewQuoteStateStore(db)
	ctx := tenantctx.WithTenant(context.Background(), 1)
	now := time.Now().UnixNano()
	couponNo := fmt.Sprintf("marketing-coupon-kernel-%d", now)
	entitlementNo := fmt.Sprintf("marketing-entitlement-kernel-%d", now)
	cleanup := func(aggregateType, key string) {
		_ = db.Exec(`DELETE FROM kernel_aggregate_events WHERE tenant_id=1 AND aggregate_type=? AND aggregate_key=?`,
			aggregateType, key).Error
		_ = db.Exec(`DELETE FROM kernel_aggregates WHERE tenant_id=1 AND aggregate_type=? AND aggregate_key=?`,
			aggregateType, key).Error
	}
	t.Cleanup(func() {
		cleanup(UserCouponAggregateType, couponNo)
		cleanup(BoxEntitlementAggregateType, entitlementNo)
	})

	tx := func(couponFrom, couponTo int32, entFrom, entTo int32) error {
		return db.Transaction(func(dbTx *gorm.DB) error {
			if err := state.TransitionCouponTx(ctx, dbTx, 1, couponNo, couponFrom, couponTo,
				json.RawMessage(`{"couponNo":"`+couponNo+`"}`), "test coupon"); err != nil {
				return err
			}
			return state.TransitionEntitlementTx(ctx, dbTx, 1, entitlementNo, entFrom, entTo,
				json.RawMessage(`{"entitlementNo":"`+entitlementNo+`"}`), "test entitlement")
		})
	}
	if err := tx(UserCouponStatusAvailable, UserCouponStatusLocked,
		EntitlementStatusAvailable, EntitlementStatusLocked); err != nil {
		t.Fatalf("lock coupon and entitlement: %v", err)
	}
	if err := tx(UserCouponStatusLocked, UserCouponStatusAvailable,
		EntitlementStatusLocked, EntitlementStatusAvailable); err != nil {
		t.Fatalf("release coupon and entitlement: %v", err)
	}
	if err := tx(UserCouponStatusAvailable, UserCouponStatusLocked,
		EntitlementStatusAvailable, EntitlementStatusLocked); err != nil {
		t.Fatalf("relock coupon and entitlement: %v", err)
	}
	if err := tx(UserCouponStatusLocked, UserCouponStatusUsed,
		EntitlementStatusLocked, EntitlementStatusUsed); err != nil {
		t.Fatalf("use coupon and entitlement: %v", err)
	}
	load := func(aggregateType, key string) (int32, int64, int64) {
		var row struct {
			State   int32
			Version int64
		}
		if err := db.Raw(`SELECT state, version FROM kernel_aggregates
			WHERE tenant_id=1 AND aggregate_type=? AND aggregate_key=?`, aggregateType, key).Scan(&row).Error; err != nil {
			t.Fatalf("load %s: %v", aggregateType, err)
		}
		var events int64
		if err := db.Raw(`SELECT COUNT(*) FROM kernel_aggregate_events
			WHERE tenant_id=1 AND aggregate_type=? AND aggregate_key=?`, aggregateType, key).Scan(&events).Error; err != nil {
			t.Fatalf("count %s events: %v", aggregateType, err)
		}
		return row.State, row.Version, events
	}
	if state, version, events := load(UserCouponAggregateType, couponNo); state != UserCouponStatusUsed || version != 4 || events != 4 {
		t.Fatalf("unexpected coupon state=%d version=%d events=%d", state, version, events)
	}
	if state, version, events := load(BoxEntitlementAggregateType, entitlementNo); state != EntitlementStatusUsed || version != 4 || events != 4 {
		t.Fatalf("unexpected entitlement state=%d version=%d events=%d", state, version, events)
	}
	// USED 后回退到 AVAILABLE 属于非法迁移，整笔事务回滚且状态不变。
	err := db.Transaction(func(dbTx *gorm.DB) error {
		return state.TransitionCouponTx(ctx, dbTx, 1, couponNo, UserCouponStatusAvailable, UserCouponStatusAvailable,
			json.RawMessage(`{}`), "invalid rollback")
	})
	if !errors.Is(err, ErrQuoteConflict) {
		t.Fatalf("expected quote conflict for invalid transition, got %v", err)
	}
	if state, version, events := load(UserCouponAggregateType, couponNo); state != UserCouponStatusUsed || version != 4 || events != 4 {
		t.Fatalf("invalid transition changed coupon state=%d version=%d events=%d", state, version, events)
	}
}
