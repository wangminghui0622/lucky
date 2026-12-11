package gamekit

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"lucky/pkg/utils/statekit"
	"os"
	"testing"
	"time"

	"lucky/pkg/utils/dbx"
	"lucky/pkg/utils/tenantctx"

	"gorm.io/gorm/logger"
)

func testSessionDB(t *testing.T) *SessionStore {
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
	return NewSessionStore(db)
}

func TestSessionStoreLifecycle(t *testing.T) {
	store := testSessionDB(t)
	ctx := tenantctx.WithTenant(context.Background(), 1)
	requestID := fmt.Sprintf("game-session-test-%d", time.Now().UnixNano())
	t.Cleanup(func() {
		_ = store.db.Exec(`DELETE FROM game_session_transitions WHERE tenant_id=1 AND mode=? AND request_id=?`,
			"test_mode", requestID).Error
		_ = store.db.Exec(`DELETE FROM game_sessions WHERE tenant_id=1 AND mode=? AND request_id=?`,
			"test_mode", requestID).Error
	})

	machine := statekit.MustMachine("test.session", []statekit.Transition{
		{From: 0, To: 1},
		{From: 1, To: 2},
	})
	created, err := store.Create(ctx, SessionInput{
		Mode: "test_mode", RequestID: requestID, UserID: 1001, PoolID: 2001,
		State: 0, Blob: json.RawMessage(`{"step":0}`),
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	loaded, err := store.Get(ctx, "test_mode", created.ID)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if loaded.State != 0 || string(loaded.Blob) != `{"step":0}` || loaded.Version != 1 {
		t.Fatalf("unexpected session: %+v", loaded)
	}

	if err := store.Transition(ctx, machine, "test_mode", created.ID, 0, 1,
		json.RawMessage(`{"step":1}`), 1); err != nil {
		t.Fatalf("transition: %v", err)
	}
	loaded, err = store.Get(ctx, "test_mode", created.ID)
	if err != nil {
		t.Fatalf("get after transition: %v", err)
	}
	if loaded.State != 1 || loaded.Version != 2 {
		t.Fatalf("unexpected transitioned session: %+v", loaded)
	}
	logs, err := store.ListTransitions(ctx, "test_mode", created.ID, 10)
	if err != nil {
		t.Fatalf("list transitions: %v", err)
	}
	if len(logs) != 2 || logs[0].FromState != 0 || logs[0].ToState != 1 {
		t.Fatalf("unexpected transition logs: %+v", logs)
	}
	if logs[1].FromState != -1 || logs[1].ToState != 0 || logs[1].Event != "create" {
		t.Fatalf("unexpected creation log: %+v", logs[1])
	}
	page, err := store.List(ctx, SessionFilter{Mode: "test_mode", RequestID: requestID, Limit: 10})
	if err != nil {
		t.Fatalf("list sessions: %v", err)
	}
	if page.Total != 1 || len(page.Sessions) != 1 || page.Sessions[0].ID != created.ID {
		t.Fatalf("unexpected session page: %+v", page)
	}
	stuckPage, err := store.List(ctx, SessionFilter{
		Mode: "test_mode", RequestID: requestID, StuckOnly: true,
		UpdatedBefore: time.Now().Add(time.Minute), Limit: 10,
	})
	if err != nil {
		t.Fatalf("list stuck sessions: %v", err)
	}
	if stuckPage.Total != 1 {
		t.Fatalf("unexpected stuck total: %+v", stuckPage)
	}
	if !IsTerminalSessionState("match", 3) || IsTerminalSessionState("match", 1) {
		t.Fatal("unexpected terminal state classification")
	}
	RegisterTerminalStates("test_mode", 7)
	if !IsTerminalSessionState("test_mode", 7) || IsTerminalSessionState("test_mode", 1) {
		t.Fatal("custom terminal states not registered")
	}

	if err := store.Transition(ctx, machine, "test_mode", created.ID, 0, 1,
		json.RawMessage(`{}`), 1); !errors.Is(err, ErrConflict) {
		t.Fatalf("stale transition should conflict, got %v", err)
	}
	if err := store.Transition(ctx, machine, "test_mode", created.ID, 1, 0,
		json.RawMessage(`{}`), 2); !errors.Is(err, ErrInvalidTransition) {
		t.Fatalf("illegal transition should be rejected, got %v", err)
	}
}

func TestSessionStoreCleanupTransitions(t *testing.T) {
	store := testSessionDB(t)
	ctx := tenantctx.WithTenant(context.Background(), 1)
	requestID := fmt.Sprintf("game-session-cleanup-%d", time.Now().UnixNano())
	t.Cleanup(func() {
		_ = store.db.Exec(`DELETE FROM game_session_transitions WHERE tenant_id=1 AND mode=? AND request_id=?`,
			"cleanup_mode", requestID).Error
		_ = store.db.Exec(`DELETE FROM game_sessions WHERE tenant_id=1 AND mode=? AND request_id=?`,
			"cleanup_mode", requestID).Error
	})
	machine := statekit.MustMachine("cleanup.session", []statekit.Transition{{From: 0, To: 1}})
	created, err := store.Create(ctx, SessionInput{
		Mode: "cleanup_mode", RequestID: requestID, UserID: 1001, PoolID: 2001,
		State: 0, Blob: json.RawMessage(`{}`),
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if err := store.Transition(ctx, machine, "cleanup_mode", created.ID, 0, 1,
		json.RawMessage(`{}`), 1); err != nil {
		t.Fatalf("transition: %v", err)
	}
	if err := store.db.Exec(`UPDATE game_session_transitions SET created_at='2000-01-01 00:00:00'
		WHERE tenant_id=1 AND mode='cleanup_mode' AND request_id=?`, requestID).Error; err != nil {
		t.Fatalf("age transitions: %v", err)
	}
	n, err := store.CleanupTransitions(ctx, time.Now().Add(-180*24*time.Hour), 1000, 10)
	if err != nil || n < 2 {
		t.Fatalf("cleanup transitions: n=%d err=%v", n, err)
	}
	logs, err := store.ListTransitions(ctx, "cleanup_mode", created.ID, 10)
	if err != nil {
		t.Fatalf("list transitions: %v", err)
	}
	if len(logs) != 0 {
		t.Fatalf("expected transitions deleted, got %+v", logs)
	}
}
