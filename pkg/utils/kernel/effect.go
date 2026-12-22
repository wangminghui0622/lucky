package kernel

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// EffectHandler 处理单个副作用。handler 必须幂等，因为内核按至少一次语义重试。
type EffectHandler func(ctx context.Context, effect EffectTask) error

// EffectRegistry 管理 effect type 到 handler 的映射。
type EffectRegistry struct {
	mu       sync.RWMutex
	handlers map[string]EffectHandler
}

func NewEffectRegistry() *EffectRegistry {
	return &EffectRegistry{handlers: make(map[string]EffectHandler)}
}

func (r *EffectRegistry) Register(effectType string, handler EffectHandler) error {
	if effectType == "" || handler == nil {
		return errors.New("kernel effect type and handler are required")
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exists := r.handlers[effectType]; exists {
		return fmt.Errorf("kernel effect handler already registered: %s", effectType)
	}
	r.handlers[effectType] = handler
	return nil
}

func (r *EffectRegistry) Get(effectType string) (EffectHandler, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	handler, ok := r.handlers[effectType]
	return handler, ok
}

// EffectWorker 从 kernel_effects 领取并执行副作用。
type EffectWorker struct {
	db          *gorm.DB
	registry    *EffectRegistry
	now         func() time.Time
	Lease       time.Duration
	MaxAttempts int32
	BackoffBase time.Duration
}

func NewEffectWorker(db *gorm.DB, registry *EffectRegistry) *EffectWorker {
	return &EffectWorker{
		db: db, registry: registry,
		now:         func() time.Time { return time.Now().UTC() },
		Lease:       30 * time.Second,
		MaxAttempts: 5,
		BackoffBase: 2 * time.Second,
	}
}

func (w *EffectWorker) WithNow(now func() time.Time) *EffectWorker {
	if now != nil {
		w.now = now
	}
	return w
}

// RunOnce 领取一批到期副作用并逐个执行，返回本轮处理数量。
func (w *EffectWorker) RunOnce(ctx context.Context, limit int) (int, error) {
	if w == nil || w.db == nil || w.registry == nil {
		return 0, errors.New("kernel effect worker is not configured")
	}
	if limit <= 0 || limit > 500 {
		limit = 50
	}
	if w.Lease <= 0 {
		w.Lease = 30 * time.Second
	}
	if w.MaxAttempts <= 0 {
		w.MaxAttempts = 5
	}
	if w.BackoffBase <= 0 {
		w.BackoffBase = 2 * time.Second
	}
	now := w.now()
	var claimed []EffectRecord
	err := w.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE", Options: "SKIP LOCKED"}).
			Where("state = ? AND available_at <= ?", EffectStatePending, now).
			Order("id").Limit(limit).Find(&claimed).Error; err != nil {
			return err
		}
		lockedUntil := now.Add(w.Lease)
		for i := range claimed {
			updated := tx.Model(&EffectRecord{}).
				Where("id = ? AND state = ?", claimed[i].ID, EffectStatePending).
				Updates(map[string]any{
					"state":        EffectStateProcessing,
					"attempts":     gorm.Expr("attempts + 1"),
					"locked_until": lockedUntil,
					"updated_at":   now,
				})
			if updated.Error != nil {
				return updated.Error
			}
			if updated.RowsAffected != 1 {
				claimed[i].ID = 0
			}
		}
		return nil
	})
	if err != nil {
		return 0, err
	}
	processed := 0
	for i := range claimed {
		row := claimed[i]
		if row.ID == 0 {
			continue
		}
		processed++
		attempts := row.Attempts + 1
		handler, ok := w.registry.Get(row.EffectType)
		if !ok {
			w.finish(ctx, row.ID, EffectStateFailed, attempts, "kernel effect handler not registered: "+row.EffectType, now)
			continue
		}
		task := EffectTask{
			ID: row.ID, TenantID: row.TenantID, AggregateID: row.AggregateID,
			AggregateType: row.AggregateType, AggregateKey: row.AggregateKey,
			AggregateVersion: row.AggregateVersion, EffectType: row.EffectType,
			Payload: row.Payload, Attempts: attempts,
		}
		if err := handler(ctx, task); err != nil {
			if attempts >= w.MaxAttempts {
				w.finish(ctx, row.ID, EffectStateFailed, attempts, truncateError(err), now)
			} else {
				availableAt := now.Add(effectBackoff(w.BackoffBase, attempts))
				_ = w.db.WithContext(ctx).Model(&EffectRecord{}).
					Where("id = ? AND state = ?", row.ID, EffectStateProcessing).
					Updates(map[string]any{
						"state":        EffectStatePending,
						"available_at": availableAt,
						"locked_until": nil,
						"last_error":   truncateError(err),
						"updated_at":   now,
					}).Error
			}
			continue
		}
		w.finish(ctx, row.ID, EffectStateDone, attempts, "", now)
	}
	return processed, nil
}

func (w *EffectWorker) finish(ctx context.Context, id int64, state uint8, attempts int32, lastError string, now time.Time) {
	_ = w.db.WithContext(ctx).Model(&EffectRecord{}).
		Where("id = ? AND state = ?", id, EffectStateProcessing).
		Updates(map[string]any{
			"state":        state,
			"attempts":     attempts,
			"locked_until": nil,
			"last_error":   lastError,
			"updated_at":   now,
		}).Error
}

func effectBackoff(base time.Duration, attempts int32) time.Duration {
	if attempts < 1 {
		attempts = 1
	}
	if attempts > 6 {
		attempts = 6
	}
	delay := base * time.Duration(1<<(attempts-1))
	if maxDelay := 5 * time.Minute; delay > maxDelay {
		return maxDelay
	}
	return delay
}

func truncateError(err error) string {
	if err == nil {
		return ""
	}
	text := err.Error()
	if len(text) > 1000 {
		return text[:1000]
	}
	return text
}
