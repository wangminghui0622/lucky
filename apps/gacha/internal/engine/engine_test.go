package engine

import (
	"context"
	"encoding/json"
	"testing"

	"lucky/pkg/utils/gamekit"
)

func TestRegisterEngines(t *testing.T) {
	registry := gamekit.NewRegistry()
	if err := Register(registry, nil); err != nil {
		t.Fatalf("register engines: %v", err)
	}
	modes := registry.Modes()
	if len(modes) != 3 || modes[0] != "gashapon" || modes[1] != "infinite" || modes[2] != "match" {
		t.Fatalf("unexpected registered modes: %v", modes)
	}
	for _, mode := range modes {
		engine, ok := registry.Get(mode)
		if !ok || engine.Machine() == nil {
			t.Fatalf("engine %s missing state machine", mode)
		}
	}
}

func TestEngineStartValidatesOptions(t *testing.T) {
	gashapon := NewGashaponEngine(nil)
	if _, err := gashapon.Start(context.Background(), gamekit.StartInput{}); err == nil {
		t.Fatal("gashapon start should require engineSeed")
	}
	infinite := NewInfiniteEngine(nil)
	if _, err := infinite.Start(context.Background(), gamekit.StartInput{}); err == nil {
		t.Fatal("infinite start should require engineSeed")
	}
	match := NewMatchEngine(nil)
	if _, err := match.Start(context.Background(), gamekit.StartInput{
		Options: json.RawMessage(`{`),
	}); err == nil {
		t.Fatal("match start should reject invalid options JSON")
	}
}
