package saga

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// Runner 负责创建、推进和恢复 SAGA 实例。
type Runner struct {
	db          *gorm.DB
	registry    *Registry
	now         func() time.Time
	Lease       time.Duration
	BackoffBase time.Duration
}

func NewRunner(db *gorm.DB, registry *Registry) *Runner {
	return &Runner{
		db: db, registry: registry,
		now:         func() time.Time { return time.Now().UTC() },
		Lease:       30 * time.Second,
		BackoffBase: 2 * time.Second,
	}
}

func (r *Runner) WithNow(now func() time.Time) *Runner {
	if now != nil {
		r.now = now
	}
	return r
}

func (r *Runner) nowMillis() int64 {
	return r.now().UnixMilli()
}

func (r *Runner) leaseDuration() time.Duration {
	if r.Lease <= 0 {
		return 30 * time.Second
	}
	return r.Lease
}

func (r *Runner) backoff(attempts int32) time.Duration {
	base := r.BackoffBase
	if base <= 0 {
		base = 2 * time.Second
	}
	if attempts < 1 {
		attempts = 1
	}
	if attempts > 6 {
		attempts = 6
	}
	delay := base * time.Duration(1<<(attempts-1))
	if delay > 5*time.Minute {
		return 5 * time.Minute
	}
	return delay
}

// Get 读取单个 SAGA 实例，供调用方在同步推进后检查最终状态。
func (r *Runner) Get(ctx context.Context, id int64) (*Instance, error) {
	if r == nil || r.db == nil {
		return nil, errors.New("saga runner is not configured")
	}
	var instance Instance
	err := r.db.WithContext(ctx).Where("id = ?", id).First(&instance).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrSagaNotFound
	}
	if err != nil {
		return nil, err
	}
	return &instance, nil
}

// Start 幂等创建一个 SAGA 实例；相同 tenant/type/key 已存在时返回已有实例。
func (r *Runner) Start(ctx context.Context, tenantID int64, sagaType, sagaKey string, payload json.RawMessage) (*Instance, error) {
	if r == nil || r.db == nil || r.registry == nil {
		return nil, errors.New("saga runner is not configured")
	}
	if tenantID <= 0 {
		return nil, ErrInvalidConfig
	}
	sagaType = sanitizeSagaKey(sagaType)
	sagaKey = sanitizeSagaKey(sagaKey)
	if sagaType == "" || sagaKey == "" {
		return nil, ErrInvalidConfig
	}
	def, ok := r.registry.Get(sagaType)
	if !ok {
		return nil, ErrTypeNotFound
	}
	if len(payload) == 0 {
		payload = json.RawMessage(`{}`)
	}
	now := r.nowMillis()
	instance := &Instance{
		TenantID: tenantID, SagaType: sagaType, SagaKey: sagaKey,
		State: StateRunning, StepIndex: 0, Attempts: 0, MaxAttempts: def.MaxAttempts,
		Payload: payload, Metadata: json.RawMessage(`{}`), LastError: "",
		NextRunAt: now, LockedUntil: 0, Version: 1, CreatedAt: now, UpdatedAt: now,
	}
	created := r.db.WithContext(ctx).Clauses(clause.OnConflict{DoNothing: true}).Create(instance)
	if created.Error != nil {
		return nil, created.Error
	}
	if created.RowsAffected == 1 {
		return instance, nil
	}
	var existing Instance
	if err := r.db.WithContext(ctx).
		Where("tenant_id = ? AND saga_type = ? AND saga_key = ?", tenantID, sagaType, sagaKey).
		First(&existing).Error; err != nil {
		return nil, err
	}
	return &existing, nil
}

// RunOnce 扫描并处理一批到期 SAGA 实例，返回本轮处理数量。
func (r *Runner) RunOnce(ctx context.Context, limit int) (int, error) {
	if r == nil || r.db == nil || r.registry == nil {
		return 0, errors.New("saga runner is not configured")
	}
	if limit <= 0 || limit > 500 {
		limit = 50
	}
	now := r.nowMillis()
	var ids []int64
	err := r.db.WithContext(ctx).Model(&Instance{}).
		Where("state IN (?, ?)", StateRunning, StateCompensating).
		Where("next_run_at_unix_millis <= ?", now).
		Where("(locked_until_unix_millis = 0 OR locked_until_unix_millis < ?)", now).
		Order("id").Limit(limit).Pluck("id", &ids).Error
	if err != nil {
		return 0, err
	}
	processed := 0
	var failures []error
	for _, id := range ids {
		if err := r.Advance(ctx, id); err != nil {
			failures = append(failures, fmt.Errorf("saga %d: %w", id, err))
		}
		processed++
	}
	return processed, errors.Join(failures...)
}

// Advance 领取并推进单个 SAGA 实例；若实例已被其他 worker 锁定或已终结则直接返回。
func (r *Runner) Advance(ctx context.Context, id int64) error {
	if r == nil || r.db == nil || r.registry == nil {
		return errors.New("saga runner is not configured")
	}
	now := r.now()
	nowMs := now.UnixMilli()
	var claimed Instance
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var row Instance
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE", Options: "SKIP LOCKED"}).
			Where("id = ? AND state IN (?, ?) AND next_run_at_unix_millis <= ? AND (locked_until_unix_millis = 0 OR locked_until_unix_millis < ?)",
				id, StateRunning, StateCompensating, nowMs, nowMs).
			First(&row).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return nil
			}
			return err
		}
		nextVersion := row.Version + 1
		updated := tx.Model(&Instance{}).
			Where("id = ? AND version = ?", row.ID, row.Version).
			Updates(map[string]any{
				"locked_until_unix_millis": now.Add(r.leaseDuration()).UnixMilli(),
				"version":                  nextVersion,
				"updated_at_unix_millis":   nowMs,
			})
		if updated.Error != nil {
			return updated.Error
		}
		if updated.RowsAffected != 1 {
			return ErrSagaConflict
		}
		row.LockedUntil = now.Add(r.leaseDuration()).UnixMilli()
		row.Version = nextVersion
		claimed = row
		return nil
	})
	if err != nil {
		return err
	}
	if claimed.ID == 0 {
		return nil
	}

	def, ok := r.registry.Get(claimed.SagaType)
	if !ok {
		return r.finish(ctx, &claimed, map[string]any{
			"state":                    StateFailed,
			"last_error":               "saga definition not found: " + claimed.SagaType,
			"locked_until_unix_millis": 0,
		})
	}
	if err := ensureMetadata(&claimed); err != nil {
		return err
	}

	switch claimed.State {
	case StateRunning:
		if int(claimed.StepIndex) >= len(def.Steps) {
			return r.finish(ctx, &claimed, map[string]any{
				"state":                    StateCompleted,
				"locked_until_unix_millis": 0,
			})
		}
		step := def.Steps[claimed.StepIndex]
		stepErr := step.Execute(ctx, &claimed)
		if stepErr == nil {
			nextIndex := claimed.StepIndex + 1
			nextState := uint8(StateRunning)
			if int(nextIndex) >= len(def.Steps) {
				nextState = StateCompleted
			}
			return r.finish(ctx, &claimed, map[string]any{
				"state":                    nextState,
				"step_index":               nextIndex,
				"attempts":                 0,
				"last_error":               "",
				"next_run_at_unix_millis":  nowMs,
				"locked_until_unix_millis": 0,
				"metadata":                 claimed.Metadata,
			})
		}
		attempts := claimed.Attempts + 1
		nextState := uint8(StateRunning)
		nextRun := now.Add(r.backoff(attempts)).UnixMilli()
		if IsPermanent(stepErr) || attempts >= claimed.MaxAttempts {
			nextState = StateCompensating
			nextRun = nowMs
		}
		return r.finish(ctx, &claimed, map[string]any{
			"state":                    nextState,
			"attempts":                 attempts,
			"last_error":               truncateSagaError(stepErr),
			"next_run_at_unix_millis":  nextRun,
			"locked_until_unix_millis": 0,
			"metadata":                 claimed.Metadata,
		})
	case StateCompensating:
		if claimed.StepIndex <= 0 {
			return r.finish(ctx, &claimed, map[string]any{
				"state":                    StateCompensated,
				"locked_until_unix_millis": 0,
			})
		}
		stepIndex := claimed.StepIndex - 1
		step := def.Steps[stepIndex]
		var compensateErr error
		if step.Compensate != nil {
			compensateErr = step.Compensate(ctx, &claimed)
		}
		if compensateErr == nil {
			nextIndex := claimed.StepIndex - 1
			nextState := uint8(StateCompensating)
			if nextIndex <= 0 {
				nextState = StateCompensated
			}
			return r.finish(ctx, &claimed, map[string]any{
				"state":                    nextState,
				"step_index":               nextIndex,
				"attempts":                 0,
				"next_run_at_unix_millis":  nowMs,
				"locked_until_unix_millis": 0,
				"metadata":                 claimed.Metadata,
			})
		}
		attempts := claimed.Attempts + 1
		nextState := uint8(StateCompensating)
		nextRun := now.Add(r.backoff(attempts)).UnixMilli()
		if attempts >= claimed.MaxAttempts {
			nextState = StateFailed
			nextRun = nowMs
		}
		return r.finish(ctx, &claimed, map[string]any{
			"state":                    nextState,
			"attempts":                 attempts,
			"last_error":               truncateSagaError(compensateErr),
			"next_run_at_unix_millis":  nextRun,
			"locked_until_unix_millis": 0,
			"metadata":                 claimed.Metadata,
		})
	default:
		return nil
	}
}

func (r *Runner) finish(ctx context.Context, instance *Instance, updates map[string]any) error {
	updates["updated_at_unix_millis"] = r.nowMillis()
	updates["version"] = instance.Version + 1
	updated := r.db.WithContext(ctx).Model(&Instance{}).
		Where("id = ? AND version = ?", instance.ID, instance.Version).
		Updates(updates)
	if updated.Error != nil {
		return updated.Error
	}
	if updated.RowsAffected != 1 {
		return ErrSagaConflict
	}
	return nil
}

func ensureMetadata(instance *Instance) error {
	if len(instance.Metadata) == 0 {
		instance.Metadata = json.RawMessage(`{}`)
	}
	if len(instance.Payload) == 0 {
		instance.Payload = json.RawMessage(`{}`)
	}
	return nil
}

func truncateSagaError(err error) string {
	if err == nil {
		return ""
	}
	text := err.Error()
	if len(text) > 1000 {
		return text[:1000]
	}
	return text
}
