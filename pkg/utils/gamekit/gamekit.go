// Package gamekit 定义玩法接入契约。新玩法只实现自己的状态图、命令处理、
// 结算和快照；订单、支付、资格、风控、库存、outbox、幂等和恢复由公共链路复用。
package gamekit

import (
	"context"
	"encoding/json"
	"fmt"
	"lucky/pkg/utils/statekit"
	"sort"
)

type SessionID int64

type Command struct {
	Type    string
	Payload json.RawMessage
}

type Event struct {
	Type    string
	Payload json.RawMessage
}

type StartInput struct {
	TenantID  int64
	UserID    int64
	PoolID    int64
	RequestID string
	Count     int32
	// Options 保存玩法自己的启动参数，例如支付方式、引擎种子、外观预设。
	Options json.RawMessage
}

type Snapshot struct {
	State   int32
	Blob    json.RawMessage
	Version int64
}

type Result struct {
	State  int32
	Blob   json.RawMessage
	Events []Event
}

type Settlement struct {
	State  int32
	Blob   json.RawMessage
	Events []Event
}

type Engine interface {
	Mode() string
	Machine() *statekit.Machine
	Start(ctx context.Context, input StartInput) (SessionID, error)
	Handle(ctx context.Context, sessionID SessionID, command Command) (Result, error)
	Settle(ctx context.Context, sessionID SessionID) (Settlement, error)
	Snapshot(ctx context.Context, sessionID SessionID) (Snapshot, error)
}

type Registry struct {
	engines map[string]Engine
}

func NewRegistry() *Registry {
	return &Registry{engines: make(map[string]Engine)}
}

func (r *Registry) Register(engine Engine) error {
	if engine == nil {
		return fmt.Errorf("game engine is nil")
	}
	mode := engine.Mode()
	if mode == "" {
		return fmt.Errorf("game engine mode is required")
	}
	if engine.Machine() == nil {
		return fmt.Errorf("%s: state machine is required", mode)
	}
	if _, exists := r.engines[mode]; exists {
		return fmt.Errorf("%s: game engine already registered", mode)
	}
	r.engines[mode] = engine
	return nil
}

func (r *Registry) Get(mode string) (Engine, bool) {
	engine, ok := r.engines[mode]
	return engine, ok
}

func (r *Registry) Modes() []string {
	out := make([]string, 0, len(r.engines))
	for mode := range r.engines {
		out = append(out, mode)
	}
	sort.Strings(out)
	return out
}
