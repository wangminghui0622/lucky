package kernel

import (
	"context"
	"encoding/json"
	"os"
	"strings"
	"sync"
	"testing"

	"gorm.io/gorm/logger"
	"lucky/pkg/utils/dbx"
)

type testDecider struct {
	mu sync.Mutex
}

func (d *testDecider) AggregateType() string { return "test.order" }
func (d *testDecider) InitialState() int32   { return 0 }
func (d *testDecider) Decide(_ context.Context, aggregate Aggregate, command Command) (Result, error) {
	if command.Type != "draw" {
		return Result{}, ErrInvalidCommand
	}
	state := aggregate.State + 1
	return Result{
		State: state,
		Blob:  json.RawMessage(`{"state":` + string(rune('0'+state)) + `}`),
		Events: []Event{{
			Type: "drawn", Payload: json.RawMessage(`{"requestId":"r1"}`),
		}},
		Effects: []Effect{{
			Type: "prize.grant", Payload: json.RawMessage(`{"requestId":"r1"}`),
		}},
	}, nil
}

func TestRegistryRegisterAndDuplicate(t *testing.T) {
	reg := NewRegistry()
	d := &testDecider{}
	if err := reg.Register(d); err != nil {
		t.Fatal(err)
	}
	if err := reg.Register(d); err == nil {
		t.Fatal("expected duplicate decider error")
	}
	if got, ok := reg.Get("test.order"); !ok || got.AggregateType() != "test.order" {
		t.Fatal("decider not found")
	}
	if types := reg.Types(); len(types) != 1 || types[0] != "test.order" {
		t.Fatalf("unexpected types: %v", types)
	}
}

func testKernelDB(t *testing.T) *GormStore {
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
	if err := db.AutoMigrate(&Aggregate{}, &AggregateEventRecord{}, &EffectRecord{}); err != nil {
		t.Fatalf("migrate kernel tables: %v", err)
	}
	cleanup := func() {
		_ = db.Where("tenant_id = ?", 9100).Delete(&AggregateEventRecord{}).Error
		_ = db.Where("tenant_id = ?", 9100).Delete(&EffectRecord{}).Error
		_ = db.Where("tenant_id = ?", 9100).Delete(&Aggregate{}).Error
	}
	cleanup()
	t.Cleanup(cleanup)
	reg := NewRegistry()
	reg.MustRegister(&testDecider{})
	return NewGormStore(db, reg)
}

func TestGormStoreExecuteAndEffectWorker(t *testing.T) {
	store := testKernelDB(t)
	ctx := context.Background()
	ref := AggregateRef{TenantID: 9100, Type: "test.order", Key: "order-1"}
	command := Command{Type: "draw", Payload: json.RawMessage(`{}`)}

	first, events, err := store.Execute(ctx, ref, command)
	if err != nil {
		t.Fatalf("execute first: %v", err)
	}
	if first.State != 1 || first.Version != 1 || len(events) != 1 {
		t.Fatalf("unexpected first result: %+v events=%d", first, len(events))
	}
	second, _, err := store.Execute(ctx, ref, command)
	if err != nil {
		t.Fatalf("execute second: %v", err)
	}
	if second.State != 2 || second.Version != 2 {
		t.Fatalf("unexpected second result: %+v", second)
	}
	eventRows, err := store.Events(ctx, first.ID, 10)
	if err != nil {
		t.Fatalf("events: %v", err)
	}
	if len(eventRows) != 2 || eventRows[1].AggregateVersion != 2 {
		t.Fatalf("unexpected event rows: %+v", eventRows)
	}

	handled := 0
	effects := NewEffectRegistry()
	if err := effects.Register("prize.grant", func(_ context.Context, task EffectTask) error {
		handled++
		if !strings.Contains(string(task.Payload), "r1") {
			t.Fatalf("unexpected effect payload: %s", task.Payload)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	worker := NewEffectWorker(store.db, effects)
	if count, err := worker.RunOnce(ctx, 10); err != nil || count != 2 || handled != 2 {
		t.Fatalf("effect worker count=%d handled=%d err=%v", count, handled, err)
	}
	var pending int64
	if err := store.db.Model(&EffectRecord{}).Where("tenant_id = ? AND state = ?", 9100, EffectStatePending).Count(&pending).Error; err != nil {
		t.Fatal(err)
	}
	if pending != 0 {
		t.Fatalf("expected all effects done, pending=%d", pending)
	}
}
