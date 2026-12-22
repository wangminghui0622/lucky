package store

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"testing"
	"time"

	"lucky/pkg/utils/dbx"
	"lucky/pkg/utils/tenantctx"

	"gorm.io/gorm/logger"
)

func TestCreditWritesKernelOutboxEffect(t *testing.T) {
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
	s := New(db)
	ctx := tenantctx.WithTenant(context.Background(), 1)
	requestID := fmt.Sprintf("assets-kernel-outbox-%d", time.Now().UnixNano())
	userID := int64(980001)
	eventKey := "wallet.credit:" + requestID
	t.Cleanup(func() {
		_ = db.Exec(`DELETE FROM wallet_ledgers WHERE tenant_id=1 AND request_id=?`, requestID).Error
		_ = db.Exec(`DELETE FROM wallet_accounts WHERE tenant_id=1 AND user_id=?`, userID).Error
		_ = db.Exec(`DELETE FROM kernel_effects WHERE tenant_id=1 AND effect_type='outbox.publish' AND aggregate_key=?`, eventKey).Error
		_ = db.Exec(`DELETE FROM kernel_aggregates WHERE tenant_id=1 AND aggregate_type='outbox.event' AND aggregate_key=?`, eventKey).Error
	})

	if err := s.Credit(ctx, requestID, userID, WalletKindCash, 100, "test", requestID); err != nil {
		t.Fatalf("credit: %v", err)
	}
	var row struct {
		EffectType string
		Payload    string
		State      uint8
	}
	res := db.Raw(`SELECT effect_type, payload, state FROM kernel_effects
		WHERE tenant_id=1 AND effect_type='outbox.publish' AND aggregate_key=?`, eventKey).Scan(&row)
	if res.Error != nil {
		t.Fatalf("load kernel effect: %v", res.Error)
	}
	if res.RowsAffected != 1 {
		t.Fatalf("expected 1 kernel effect, got %d", res.RowsAffected)
	}
	if row.EffectType != "outbox.publish" || row.State != 1 {
		t.Fatalf("unexpected kernel effect type=%s state=%d", row.EffectType, row.State)
	}
	var payload struct {
		Source      string `json:"source"`
		EventKey    string `json:"eventKey"`
		AggregateID string `json:"aggregateId"`
		EventType   string `json:"eventType"`
		Payload     struct {
			UserID     int64 `json:"userId"`
			WalletKind int32 `json:"walletKind"`
			AmountFen  int64 `json:"amountFen"`
		} `json:"payload"`
	}
	if err := json.Unmarshal([]byte(row.Payload), &payload); err != nil {
		t.Fatalf("decode outbox event: %v", err)
	}
	if payload.Source != "assets" || payload.EventKey != eventKey || payload.AggregateID != requestID ||
		payload.EventType != "wallet.credit" || payload.Payload.UserID != userID ||
		payload.Payload.AmountFen != 100 {
		t.Fatalf("unexpected outbox payload: %+v", payload)
	}
}
