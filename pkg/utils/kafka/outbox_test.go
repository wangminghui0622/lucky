package kafka

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"lucky/pkg/utils/dbx"

	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func testDB(t *testing.T) *gorm.DB {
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
	return db
}

func TestOutboxClaimMarkAndCleanup(t *testing.T) {
	db := testDB(t)
	table := fmt.Sprintf("kafka_outbox_test_%d", time.Now().UnixNano())
	create := fmt.Sprintf(`CREATE TABLE %s (
		id bigint NOT NULL AUTO_INCREMENT,
		tenant_id bigint NOT NULL,
		event_key varchar(128) NOT NULL,
		aggregate_id varchar(64) NOT NULL DEFAULT '',
		event_type varchar(64) NOT NULL,
		payload text NOT NULL,
		status tinyint NOT NULL DEFAULT 0,
		attempts int NOT NULL DEFAULT 0,
		publish_attempts int NOT NULL DEFAULT 0,
		next_at datetime NOT NULL DEFAULT CURRENT_TIMESTAMP,
		last_error varchar(512) NOT NULL DEFAULT '',
		created_at datetime NOT NULL DEFAULT CURRENT_TIMESTAMP,
		updated_at datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
		PRIMARY KEY (id)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`, table)
	if err := db.Exec(create).Error; err != nil {
		t.Fatalf("create table: %v", err)
	}
	t.Cleanup(func() { _ = db.Exec("DROP TABLE IF EXISTS " + table).Error })
	if err := validateOutboxSchema(context.Background(), db, table); err != nil {
		t.Fatalf("validate schema: %v", err)
	}

	insert := fmt.Sprintf(`INSERT INTO %s
		(tenant_id, event_key, aggregate_id, event_type, payload, status, publish_attempts, next_at, created_at, updated_at)
		VALUES
		(1, 'e1', 'a1', 'test', '{"x":1}', 0, 0, NOW(), NOW(), NOW()),
		(1, 'e2', 'a2', 'test', '{"x":2}', 0, 0, NOW(), NOW(), NOW())`, table)
	if err := db.Exec(insert).Error; err != nil {
		t.Fatalf("insert rows: %v", err)
	}

	cfg := OutboxConfig{DB: db, Table: table, Source: "test", BatchSize: 10}
	rows, err := claimOutbox(context.Background(), cfg)
	if err != nil {
		t.Fatalf("claim: %v", err)
	}
	if len(rows) != 2 {
		t.Fatalf("expected 2 rows, got %d", len(rows))
	}

	for _, row := range rows {
		var status, attempts int
		if err := db.Table(table).Select("status", "publish_attempts").
			Where("id = ?", row.ID).Row().Scan(&status, &attempts); err != nil {
			t.Fatalf("scan claimed row: %v", err)
		}
		if status != 1 || attempts != 1 {
			t.Fatalf("unexpected claimed row id=%d status=%d attempts=%d", row.ID, status, attempts)
		}
	}

	if err := markOutboxDone(context.Background(), cfg, rows[0].ID); err != nil {
		t.Fatalf("mark done: %v", err)
	}
	if err := markOutboxFailed(context.Background(), cfg, rows[1].ID, "test failure"); err != nil {
		t.Fatalf("mark failed: %v", err)
	}

	var doneStatus, doneAttempts, failedStatus int
	if err := db.Table(table).Select("status", "publish_attempts").
		Where("id = ?", rows[0].ID).Row().Scan(&doneStatus, &doneAttempts); err != nil {
		t.Fatalf("scan done row: %v", err)
	}
	if err := db.Table(table).Select("status").
		Where("id = ?", rows[1].ID).Row().Scan(&failedStatus); err != nil {
		t.Fatalf("scan failed row: %v", err)
	}
	if doneStatus != 2 || doneAttempts != 0 {
		t.Fatalf("unexpected done row status=%d attempts=%d", doneStatus, doneAttempts)
	}
	if failedStatus != 3 {
		t.Fatalf("unexpected failed row status=%d", failedStatus)
	}

	var oldID int64
	if err := db.Exec(fmt.Sprintf(`INSERT INTO %s
		(tenant_id, event_key, aggregate_id, event_type, payload, status, created_at, updated_at)
		VALUES (1, 'old', 'old', 'test', '{}', 2, DATE_SUB(NOW(), INTERVAL 31 DAY), DATE_SUB(NOW(), INTERVAL 31 DAY))`, table)).
		Error; err != nil {
		t.Fatalf("insert old row: %v", err)
	}
	if err := db.Table(table).Select("id").Where("event_key = ?", "old").Row().Scan(&oldID); err != nil {
		t.Fatalf("scan old row: %v", err)
	}

	cleanupOutbox(context.Background(), cfg)

	var oldCount int64
	if err := db.Table(table).Where("id = ?", oldID).Count(&oldCount).Error; err != nil {
		t.Fatalf("count old row: %v", err)
	}
	if oldCount != 0 {
		t.Fatalf("expected old row deleted, got %d", oldCount)
	}

	var remaining int64
	if err := db.Table(table).Where("id IN ?", []int64{rows[0].ID, rows[1].ID}).Count(&remaining).Error; err != nil {
		t.Fatalf("count remaining: %v", err)
	}
	if remaining != 2 {
		t.Fatalf("expected recent rows kept, got %d", remaining)
	}
}
