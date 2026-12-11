package gamekit

import (
	"context"
	"encoding/json"
	"lucky/pkg/utils/statekit"
	"testing"
)

type fakeEngine struct {
	mode string
}

func (f fakeEngine) Mode() string { return f.mode }
func (f fakeEngine) Machine() *statekit.Machine {
	return statekit.MustMachine(f.mode, []statekit.Transition{{From: 0, To: 1}})
}
func (f fakeEngine) Start(context.Context, StartInput) (SessionID, error) { return 1, nil }
func (f fakeEngine) Handle(context.Context, SessionID, Command) (Result, error) {
	return Result{State: 1, Blob: json.RawMessage(`{}`)}, nil
}
func (f fakeEngine) Settle(context.Context, SessionID) (Settlement, error) {
	return Settlement{State: 1, Blob: json.RawMessage(`{}`)}, nil
}
func (f fakeEngine) Snapshot(context.Context, SessionID) (Snapshot, error) {
	return Snapshot{State: 1, Blob: json.RawMessage(`{}`)}, nil
}

func TestRegistryRegisterAndDuplicate(t *testing.T) {
	registry := NewRegistry()
	if err := registry.Register(fakeEngine{mode: "memory_match"}); err != nil {
		t.Fatalf("register: %v", err)
	}
	if _, ok := registry.Get("memory_match"); !ok {
		t.Fatal("engine not found")
	}
	if got := registry.Modes(); len(got) != 1 || got[0] != "memory_match" {
		t.Fatalf("unexpected modes: %v", got)
	}
	if err := registry.Register(fakeEngine{mode: "memory_match"}); err == nil {
		t.Fatal("expected duplicate registration error")
	}
	if err := registry.Register(fakeEngine{}); err == nil {
		t.Fatal("expected empty mode error")
	}
}
