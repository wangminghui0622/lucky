// Package kernel 提供统一的状态聚合内核。
//
// 内核只负责“给定当前聚合状态 + 命令，确定性地产生下一状态、事件和副作用”，
// 不关心 MySQL/Redis/Kafka 细节。持久化默认使用项目现有的 GORM 实现，
// 业务代码仍然在各自的本地事务里调用，保持老项目零侵入迁移。
package kernel

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"
)

var (
	ErrAggregateNotFound = errors.New("kernel aggregate not found")
	ErrAggregateConflict = errors.New("kernel aggregate version conflict")
	ErrDeciderNotFound   = errors.New("kernel decider not found")
	ErrInvalidAggregate  = errors.New("invalid kernel aggregate")
	ErrInvalidCommand    = errors.New("invalid kernel command")
)

// AggregateRef 唯一标识一个聚合实例。
type AggregateRef struct {
	TenantID int64
	Type     string
	Key      string
}

// Aggregate 是聚合根快照。
type Aggregate struct {
	ID            int64           `gorm:"column:id;primaryKey;autoIncrement"`
	TenantID      int64           `gorm:"column:tenant_id"`
	Type          string          `gorm:"column:aggregate_type;type:varchar(64);not null"`
	Key           string          `gorm:"column:aggregate_key;type:varchar(128);not null"`
	State         int32           `gorm:"column:state"`
	Blob          json.RawMessage `gorm:"column:state_blob;type:mediumtext;not null"`
	Version       int64           `gorm:"column:version"`
	LastErrorCode string          `gorm:"column:last_error_code;type:varchar(64);not null"`
	CreatedAt     time.Time       `gorm:"column:created_at;autoCreateTime"`
	UpdatedAt     time.Time       `gorm:"column:updated_at;autoUpdateTime"`
}

func (Aggregate) TableName() string { return "kernel_aggregates" }

// Command 是一次状态变更请求。
type Command struct {
	Type    string
	Payload json.RawMessage
	Actor   string
}

// Event 是聚合状态迁移产生的事件，会随聚合迁移一起落库。
type Event struct {
	Type    string
	Payload json.RawMessage
}

// Effect 是迁移产生的异步副作用，写入 kernel_effects，由 EffectWorker 投递。
type Effect struct {
	Type    string
	Payload json.RawMessage
}

// Result 是 Decider 对一条命令的确定性响应。
type Result struct {
	State   int32
	Blob    json.RawMessage
	Events  []Event
	Effects []Effect
}

// Decider 是业务聚合的纯决策器。同一个聚合状态和命令必须产生相同结果。
type Decider interface {
	AggregateType() string
	InitialState() int32
	Decide(ctx context.Context, aggregate Aggregate, command Command) (Result, error)
}

// TransitionValidator 可选接口：如果 Decider 需要额外校验 from/to 迁移，
// 可以复用 statekit.Machine 实现此接口，GormStore 会在落库前调用。
type TransitionValidator interface {
	ValidateTransition(from, to int32) error
}

// Registry 管理所有聚合决策器。
type Registry struct {
	mu       sync.RWMutex
	deciders map[string]Decider
}

func NewRegistry() *Registry {
	return &Registry{deciders: make(map[string]Decider)}
}

func (r *Registry) Register(decider Decider) error {
	if decider == nil {
		return errors.New("kernel decider is nil")
	}
	typ := strings.TrimSpace(decider.AggregateType())
	if typ == "" {
		return errors.New("kernel decider aggregate type is required")
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exists := r.deciders[typ]; exists {
		return fmt.Errorf("kernel decider already registered: %s", typ)
	}
	r.deciders[typ] = decider
	return nil
}

func (r *Registry) MustRegister(decider Decider) {
	if err := r.Register(decider); err != nil {
		panic(err)
	}
}

func (r *Registry) Get(aggregateType string) (Decider, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	decider, ok := r.deciders[aggregateType]
	return decider, ok
}

func (r *Registry) Types() []string {
	r.mu.RLock()
	out := make([]string, 0, len(r.deciders))
	for typ := range r.deciders {
		out = append(out, typ)
	}
	r.mu.RUnlock()
	sort.Strings(out)
	return out
}
