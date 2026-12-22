// Package saga 提供基于 GORM 的通用 SAGA 编排与补偿框架。
//
// 设计目标：
//   - 每个 SAGA 实例持久化到 saga_instances，状态、步骤进度和租约可恢复；
//   - 每一步 Execute / Compensate 都要求幂等，失败按退避重试；
//   - 达到最大重试次数或遇到 Permanent 错误时自动进入逆向补偿；
//   - 不依赖特定 MQ/Redis，MySQL + GORM 即可实现崩溃恢复。
package saga

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"
	"sync"
)

const (
	StateRunning      uint8 = 1
	StateCompleted    uint8 = 2
	StateCompensating uint8 = 3
	StateCompensated  uint8 = 4
	StateFailed       uint8 = 5
)

var (
	ErrSagaNotFound  = errors.New("saga instance not found")
	ErrSagaConflict  = errors.New("saga instance conflict")
	ErrTypeNotFound  = errors.New("saga definition not found")
	ErrInvalidConfig = errors.New("invalid saga configuration")
)

// Instance 是一条持久化的 SAGA 实例。
type Instance struct {
	ID          int64           `gorm:"column:id;primaryKey;autoIncrement"`
	TenantID    int64           `gorm:"column:tenant_id"`
	SagaType    string          `gorm:"column:saga_type;type:varchar(64);not null"`
	SagaKey     string          `gorm:"column:saga_key;type:varchar(128);not null"`
	State       uint8           `gorm:"column:state"`
	StepIndex   int32           `gorm:"column:step_index"`
	Attempts    int32           `gorm:"column:attempts"`
	MaxAttempts int32           `gorm:"column:max_attempts"`
	Payload     json.RawMessage `gorm:"column:payload;type:mediumtext;not null"`
	Metadata    json.RawMessage `gorm:"column:metadata;type:mediumtext;not null"`
	LastError   string          `gorm:"column:last_error;type:varchar(1024);not null"`
	NextRunAt   int64           `gorm:"column:next_run_at_unix_millis"`
	LockedUntil int64           `gorm:"column:locked_until_unix_millis"`
	Version     int64           `gorm:"column:version"`
	CreatedAt   int64           `gorm:"column:created_at_unix_millis"`
	UpdatedAt   int64           `gorm:"column:updated_at_unix_millis"`
}

func (Instance) TableName() string { return "saga_instances" }

func (i *Instance) IsTerminal() bool {
	return IsTerminal(i.State)
}

func IsTerminal(state uint8) bool {
	return state == StateCompleted || state == StateCompensated || state == StateFailed
}

// Step 是 SAGA 的一个正向/逆向动作。Execute 和 Compensate 都必须是幂等的。
type Step struct {
	Name       string
	Execute    func(ctx context.Context, instance *Instance) error
	Compensate func(ctx context.Context, instance *Instance) error
}

// Definition 描述一种 SAGA 类型及其步骤。
type Definition struct {
	Type        string
	Steps       []Step
	MaxAttempts int32
}

// Registry 管理 SAGA 定义。
type Registry struct {
	mu   sync.RWMutex
	defs map[string]Definition
}

func NewRegistry() *Registry {
	return &Registry{defs: make(map[string]Definition)}
}

func (r *Registry) Register(def Definition) error {
	if def.Type == "" || len(def.Steps) == 0 {
		return ErrInvalidConfig
	}
	for i, step := range def.Steps {
		if step.Execute == nil {
			return fmt.Errorf("%s step %d: execute is required", def.Type, i)
		}
		if step.Name == "" {
			def.Steps[i].Name = fmt.Sprintf("step-%d", i)
		}
	}
	if def.MaxAttempts <= 0 {
		def.MaxAttempts = 5
	}
	def.Steps = append([]Step(nil), def.Steps...)
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exists := r.defs[def.Type]; exists {
		return fmt.Errorf("saga definition already registered: %s", def.Type)
	}
	r.defs[def.Type] = def
	return nil
}

func (r *Registry) MustRegister(def Definition) {
	if err := r.Register(def); err != nil {
		panic(err)
	}
}

func (r *Registry) Get(sagaType string) (Definition, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	def, ok := r.defs[sagaType]
	return def, ok
}

func (r *Registry) Types() []string {
	r.mu.RLock()
	out := make([]string, 0, len(r.defs))
	for typ := range r.defs {
		out = append(out, typ)
	}
	r.mu.RUnlock()
	sort.Strings(out)
	return out
}

// Permanent 标记不可重试错误，Runner 会立即进入补偿流程。
func Permanent(err error) error {
	if err == nil {
		return nil
	}
	return &permanentError{err: err}
}

func IsPermanent(err error) bool {
	var target *permanentError
	return errors.As(err, &target)
}

type permanentError struct{ err error }

func (e *permanentError) Error() string { return e.err.Error() }
func (e *permanentError) Unwrap() error { return e.err }

func sanitizeSagaKey(value string) string {
	return strings.TrimSpace(value)
}
