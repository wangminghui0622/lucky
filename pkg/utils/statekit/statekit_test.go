package statekit

import (
	"errors"
	"testing"
)

func TestMachineTransitionAndTerminal(t *testing.T) {
	m, err := NewMachine("test", []Transition{
		{From: 0, To: 1, Name: "start"},
		{From: 1, To: 2, Name: "finish"},
	})
	if err != nil {
		t.Fatalf("new machine: %v", err)
	}
	if !m.Can(0, 1) || !m.Can(1, 2) {
		t.Fatal("expected legal transitions")
	}
	if m.Can(0, 2) {
		t.Fatal("expected illegal transition")
	}
	if !m.Can(1, 1) {
		t.Fatal("same state should be idempotent")
	}
	if !m.IsTerminal(2) || m.IsTerminal(1) {
		t.Fatal("unexpected terminal state")
	}
	if got := m.Allowed(1); len(got) != 1 || got[0] != 2 {
		t.Fatalf("unexpected allowed states: %v", got)
	}
	if err := m.Validate(0, 2); !errors.Is(err, ErrInvalidTransition) {
		t.Fatalf("expected invalid transition, got %v", err)
	}
}

func TestMachineRejectsDuplicateAndSelfTransitions(t *testing.T) {
	if _, err := NewMachine("duplicate", []Transition{
		{From: 0, To: 1},
		{From: 0, To: 1},
	}); err == nil {
		t.Fatal("expected duplicate transition error")
	}
	if _, err := NewMachine("self", []Transition{{From: 1, To: 1}}); err == nil {
		t.Fatal("expected self transition error")
	}
}
