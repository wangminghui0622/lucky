package saga

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"reflect"
	"testing"

	"gorm.io/gorm/logger"
	"lucky/pkg/utils/dbx"
)

func TestRegistryAndPermanentError(t *testing.T) {
	reg := NewRegistry()
	def := Definition{
		Type: "test.saga",
		Steps: []Step{{
			Name:    "a",
			Execute: func(context.Context, *Instance) error { return nil },
		}},
	}
	if err := reg.Register(def); err != nil {
		t.Fatal(err)
	}
	if err := reg.Register(def); err == nil {
		t.Fatal("expected duplicate definition error")
	}
	if err := Permanent(errors.New("bad")); !IsPermanent(err) {
		t.Fatal("expected permanent error")
	}
	if IsPermanent(errors.New("transient")) {
		t.Fatal("transient error marked permanent")
	}
}

func testSagaRunner(t *testing.T) *Runner {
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
	if err := db.AutoMigrate(&Instance{}); err != nil {
		t.Fatalf("migrate saga table: %v", err)
	}
	cleanup := func() {
		_ = db.Where("tenant_id = ?", 9001).Delete(&Instance{}).Error
	}
	cleanup()
	t.Cleanup(cleanup)
	return NewRunner(db, NewRegistry())
}

func TestSagaRunnerCompletesForwardSteps(t *testing.T) {
	runner := testSagaRunner(t)
	var calls []string
	runner.registry.MustRegister(Definition{
		Type: "trade.order",
		Steps: []Step{
			{Name: "reserve", Execute: func(_ context.Context, _ *Instance) error { calls = append(calls, "reserve"); return nil }},
			{Name: "draw", Execute: func(_ context.Context, _ *Instance) error { calls = append(calls, "draw"); return nil }},
		},
	})
	ctx := context.Background()
	inst, err := runner.Start(ctx, 9001, "trade.order", "req-ok", json.RawMessage(`{"requestId":"req-ok"}`))
	if err != nil {
		t.Fatalf("start: %v", err)
	}
	if inst.State != StateRunning || inst.StepIndex != 0 {
		t.Fatalf("unexpected started instance: %+v", inst)
	}
	if err := runner.Advance(ctx, inst.ID); err != nil {
		t.Fatalf("advance 1: %v", err)
	}
	if err := runner.Advance(ctx, inst.ID); err != nil {
		t.Fatalf("advance 2: %v", err)
	}
	var got Instance
	if err := runner.db.First(&got, inst.ID).Error; err != nil {
		t.Fatal(err)
	}
	if got.State != StateCompleted || got.StepIndex != 2 {
		t.Fatalf("unexpected final instance: %+v", got)
	}
	if !reflect.DeepEqual(calls, []string{"reserve", "draw"}) {
		t.Fatalf("unexpected calls: %v", calls)
	}
}

func TestSagaRunnerCompensatesCompletedSteps(t *testing.T) {
	runner := testSagaRunner(t)
	var calls []string
	runner.registry.MustRegister(Definition{
		Type: "trade.fail",
		Steps: []Step{
			{
				Name:       "reserve",
				Execute:    func(_ context.Context, _ *Instance) error { calls = append(calls, "exec:reserve"); return nil },
				Compensate: func(_ context.Context, _ *Instance) error { calls = append(calls, "comp:reserve"); return nil },
			},
			{
				Name: "draw",
				Execute: func(_ context.Context, _ *Instance) error {
					calls = append(calls, "exec:draw")
					return Permanent(errors.New("out of stock"))
				},
				Compensate: func(_ context.Context, _ *Instance) error { calls = append(calls, "comp:draw"); return nil },
			},
		},
	})
	ctx := context.Background()
	inst, err := runner.Start(ctx, 9001, "trade.fail", "req-fail", nil)
	if err != nil {
		t.Fatalf("start: %v", err)
	}
	if err := runner.Advance(ctx, inst.ID); err != nil {
		t.Fatalf("advance step 1: %v", err)
	}
	if err := runner.Advance(ctx, inst.ID); err != nil {
		t.Fatalf("advance step 2: %v", err)
	}
	var got Instance
	if err := runner.db.First(&got, inst.ID).Error; err != nil {
		t.Fatal(err)
	}
	if got.State != StateCompensating || got.StepIndex != 1 {
		t.Fatalf("expected compensating at step 1, got %+v", got)
	}
	if err := runner.Advance(ctx, inst.ID); err != nil {
		t.Fatalf("compensate: %v", err)
	}
	if err := runner.db.First(&got, inst.ID).Error; err != nil {
		t.Fatal(err)
	}
	if got.State != StateCompensated || got.StepIndex != 0 {
		t.Fatalf("unexpected compensated instance: %+v", got)
	}
	if !reflect.DeepEqual(calls, []string{"exec:reserve", "exec:draw", "comp:reserve"}) {
		t.Fatalf("unexpected calls: %v", calls)
	}
}
