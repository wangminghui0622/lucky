package gamekit

import (
	"context"
	"encoding/json"
	"errors"

	"lucky/pkg/utils/kernel"
	"lucky/pkg/utils/statekit"

	"gorm.io/gorm"
)

const (
	// SessionCommandTransition 是会话状态迁移内核命令。
	SessionCommandTransition = "transition"
	// SessionEventTransition 是会话状态迁移内核事件。
	SessionEventTransition = "game.session.transition"
)

// SessionAggregateType 返回玩法会话在统一内核中的聚合类型。
func SessionAggregateType(mode string) string {
	return "game.session." + mode
}

// SessionTransition 是写入内核的会话迁移载荷。
type SessionTransition struct {
	State  int32           `json:"state"`
	Blob   json.RawMessage `json:"blob,omitempty"`
	Reason string          `json:"reason,omitempty"`
	Actor  string          `json:"actor,omitempty"`
}

// SessionDecider 把现有 statekit.Machine 适配为 kernel.Decider。
// 迁移合法性仍由各玩法自己的状态机决定，内核只负责持久化聚合、事件和版本。
type SessionDecider struct {
	mode    string
	machine *statekit.Machine
	initial int32
}

func NewSessionDecider(mode string, machine *statekit.Machine, initial int32) *SessionDecider {
	return &SessionDecider{mode: mode, machine: machine, initial: initial}
}

func (d *SessionDecider) AggregateType() string { return SessionAggregateType(d.mode) }

func (d *SessionDecider) InitialState() int32 { return d.initial }

func (d *SessionDecider) ValidateTransition(from, to int32) error {
	if d == nil || d.machine == nil {
		return ErrInvalidTransition
	}
	return d.machine.Validate(statekit.State(from), statekit.State(to))
}

func (d *SessionDecider) Decide(_ context.Context, aggregate kernel.Aggregate, command kernel.Command) (kernel.Result, error) {
	if command.Type != SessionCommandTransition {
		return kernel.Result{}, kernel.ErrInvalidCommand
	}
	var payload SessionTransition
	if len(command.Payload) > 0 {
		if err := json.Unmarshal(command.Payload, &payload); err != nil {
			return kernel.Result{}, kernel.ErrInvalidCommand
		}
	}
	if err := d.ValidateTransition(aggregate.State, payload.State); err != nil {
		return kernel.Result{}, err
	}
	blob := payload.Blob
	if len(blob) == 0 {
		blob = aggregate.Blob
	}
	eventPayload, err := json.Marshal(map[string]any{
		"mode":      d.mode,
		"requestId": aggregate.Key,
		"fromState": aggregate.State,
		"toState":   payload.State,
		"reason":    payload.Reason,
		"actor":     payload.Actor,
	})
	if err != nil {
		return kernel.Result{}, err
	}
	return kernel.Result{
		State:  payload.State,
		Blob:   blob,
		Events: []kernel.Event{{Type: SessionEventTransition, Payload: eventPayload}},
	}, nil
}

// SessionKernel 封装玩法会话在 kernel_aggregates / kernel_aggregate_events 的落库。
type SessionKernel struct {
	store *kernel.GormStore
}

func NewSessionKernel(deciders ...kernel.Decider) *SessionKernel {
	registry := kernel.NewRegistry()
	for _, decider := range deciders {
		if decider != nil {
			registry.MustRegister(decider)
		}
	}
	return &SessionKernel{store: kernel.NewGormStore(nil, registry)}
}

func (k *SessionKernel) Ref(tenant int64, mode, requestID string) kernel.AggregateRef {
	return kernel.AggregateRef{TenantID: tenant, Type: SessionAggregateType(mode), Key: requestID}
}

// EnsureTx 在新会话创建时初始化内核聚合（版本从 0 开始，不产生额外事件）。
func (k *SessionKernel) EnsureTx(ctx context.Context, tx *gorm.DB, tenant int64, mode, requestID string, state int32, blob json.RawMessage) error {
	if k == nil || k.store == nil {
		return nil
	}
	if len(blob) == 0 {
		blob = json.RawMessage(`{}`)
	}
	return k.store.EnsureTx(ctx, tx, k.Ref(tenant, mode, requestID), state, blob)
}

// SyncStateTx 用于历史数据补建或投影修复：聚合不存在时按给定状态初始化；已存在则
// 仅在状态不同且迁移合法时推进内核聚合。
func (k *SessionKernel) SyncStateTx(ctx context.Context, tx *gorm.DB, tenant int64, mode, requestID string, state int32, blob json.RawMessage) error {
	if k == nil || k.store == nil {
		return nil
	}
	ref := k.Ref(tenant, mode, requestID)
	current, err := k.store.GetTx(ctx, tx, ref)
	if errors.Is(err, kernel.ErrAggregateNotFound) {
		return k.EnsureTx(ctx, tx, tenant, mode, requestID, state, blob)
	}
	if err != nil {
		return err
	}
	if current.State == state {
		return nil
	}
	return k.executeTx(ctx, tx, ref, state, blob, "projection.sync", "gamekit")
}

// TransitionTx 在业务事务内通过统一内核校验并记录会话状态迁移。
func (k *SessionKernel) TransitionTx(ctx context.Context, tx *gorm.DB, tenant int64, mode, requestID string,
	from, to int32, blob json.RawMessage, reason, actor string) error {
	if k == nil || k.store == nil {
		return nil
	}
	ref := k.Ref(tenant, mode, requestID)
	current, err := k.store.GetTx(ctx, tx, ref)
	if errors.Is(err, kernel.ErrAggregateNotFound) {
		if err := k.EnsureTx(ctx, tx, tenant, mode, requestID, from, blob); err != nil {
			return err
		}
	} else if err != nil {
		return err
	} else if current.State == to && from != to {
		// 重复/并发重试：聚合已是目标状态，幂等返回，不再追加事件。
		return nil
	}
	return k.executeTx(ctx, tx, ref, to, blob, reason, actor)
}

func (k *SessionKernel) executeTx(ctx context.Context, tx *gorm.DB, ref kernel.AggregateRef,
	to int32, blob json.RawMessage, reason, actor string) error {
	if len(blob) == 0 {
		blob = json.RawMessage(`{}`)
	}
	if actor == "" {
		actor = "gamekit"
	}
	payload, err := json.Marshal(SessionTransition{
		State: to, Blob: blob, Reason: reason, Actor: actor,
	})
	if err != nil {
		return err
	}
	_, _, err = k.store.ExecuteTx(ctx, tx, ref, kernel.Command{
		Type: SessionCommandTransition, Payload: payload, Actor: actor,
	})
	if errors.Is(err, statekit.ErrInvalidTransition) {
		return ErrInvalidTransition
	}
	return err
}
