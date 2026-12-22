package kernel

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// AggregateEventRecord 是落库后的聚合事件。
type AggregateEventRecord struct {
	ID               int64           `gorm:"column:id;primaryKey;autoIncrement"`
	TenantID         int64           `gorm:"column:tenant_id"`
	AggregateID      int64           `gorm:"column:aggregate_id"`
	AggregateType    string          `gorm:"column:aggregate_type;type:varchar(64);not null"`
	AggregateKey     string          `gorm:"column:aggregate_key;type:varchar(128);not null"`
	AggregateVersion int64           `gorm:"column:aggregate_version"`
	EventIndex       int32           `gorm:"column:event_index"`
	EventType        string          `gorm:"column:event_type;type:varchar(96);not null"`
	FromState        int32           `gorm:"column:from_state"`
	ToState          int32           `gorm:"column:to_state"`
	Payload          json.RawMessage `gorm:"column:payload;type:mediumtext;not null"`
	CreatedAt        time.Time       `gorm:"column:created_at;autoCreateTime"`
}

func (AggregateEventRecord) TableName() string { return "kernel_aggregate_events" }

// EffectRecord 是落库后的待执行副作用。
type EffectRecord struct {
	ID               int64           `gorm:"column:id;primaryKey;autoIncrement"`
	TenantID         int64           `gorm:"column:tenant_id"`
	AggregateID      int64           `gorm:"column:aggregate_id"`
	AggregateType    string          `gorm:"column:aggregate_type;type:varchar(64);not null"`
	AggregateKey     string          `gorm:"column:aggregate_key;type:varchar(128);not null"`
	AggregateVersion int64           `gorm:"column:aggregate_version"`
	EffectIndex      int32           `gorm:"column:effect_index"`
	EffectType       string          `gorm:"column:effect_type;type:varchar(96);not null"`
	Payload          json.RawMessage `gorm:"column:payload;type:mediumtext;not null"`
	State            uint8           `gorm:"column:state"`
	Attempts         int32           `gorm:"column:attempts"`
	AvailableAt      time.Time       `gorm:"column:available_at"`
	LockedUntil      *time.Time      `gorm:"column:locked_until"`
	LastError        string          `gorm:"column:last_error;type:varchar(1024);not null"`
	CreatedAt        time.Time       `gorm:"column:created_at;autoCreateTime"`
	UpdatedAt        time.Time       `gorm:"column:updated_at;autoUpdateTime"`
}

func (EffectRecord) TableName() string { return "kernel_effects" }

const (
	EffectStatePending    uint8 = 1
	EffectStateProcessing uint8 = 2
	EffectStateDone       uint8 = 3
	EffectStateFailed     uint8 = 4
)

// EffectTask 是交给业务 handler 执行的副作用任务。
type EffectTask struct {
	ID               int64
	TenantID         int64
	AggregateID      int64
	AggregateType    string
	AggregateKey     string
	AggregateVersion int64
	EffectType       string
	Payload          json.RawMessage
	Attempts         int32
}

// GormStore 使用 GORM 持久化聚合、事件和副作用；不改动现有业务表。
type GormStore struct {
	db       *gorm.DB
	registry *Registry
	now      func() time.Time
}

func NewGormStore(db *gorm.DB, registry *Registry) *GormStore {
	return &GormStore{db: db, registry: registry, now: func() time.Time { return time.Now().UTC() }}
}

func (s *GormStore) WithNow(now func() time.Time) *GormStore {
	if now != nil {
		s.now = now
	}
	return s
}

func validateRef(ref AggregateRef) error {
	if ref.TenantID <= 0 || ref.Type == "" || ref.Key == "" {
		return ErrInvalidAggregate
	}
	return nil
}

// EnsureTx 在事务内确保聚合存在；用于历史业务表向内核聚合平滑迁移。
// 若聚合已存在则保持不变；不存在时以给定 state/blob 作为初始快照创建，版本为 0，
// 下一条命令会推进到版本 1。
func (s *GormStore) EnsureTx(ctx context.Context, tx *gorm.DB, ref AggregateRef, state int32, blob json.RawMessage) error {
	if s == nil || tx == nil {
		return errors.New("kernel store is not configured")
	}
	if err := validateRef(ref); err != nil {
		return err
	}
	var record Aggregate
	err := tx.Where("tenant_id = ? AND aggregate_type = ? AND aggregate_key = ?",
		ref.TenantID, ref.Type, ref.Key).First(&record).Error
	if err == nil {
		return nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return err
	}
	if len(blob) == 0 {
		blob = json.RawMessage(`{}`)
	}
	record = Aggregate{
		TenantID: ref.TenantID, Type: ref.Type, Key: ref.Key,
		State: state, Blob: blob, Version: 0,
	}
	// 不先做 FOR UPDATE：对不存在的唯一键加锁会形成间隙锁，高并发创建
	// 不同聚合时容易互相死锁。直接 INSERT ... ON CONFLICT DO NOTHING，
	// 冲突时再读取已存在聚合即可。
	created := tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&record)
	if created.Error != nil {
		return created.Error
	}
	if created.RowsAffected == 0 {
		// 冲突后读取要用当前读，避免 REPEATABLE READ 快照看不到刚提交的聚合。
		return tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("tenant_id = ? AND aggregate_type = ? AND aggregate_key = ?", ref.TenantID, ref.Type, ref.Key).
			First(&record).Error
	}
	return nil
}

// Execute 在独立事务中执行一条命令。
func (s *GormStore) Execute(ctx context.Context, ref AggregateRef, command Command) (*Aggregate, []Event, error) {
	if s == nil || s.db == nil || s.registry == nil {
		return nil, nil, errors.New("kernel store is not configured")
	}
	var (
		aggregate *Aggregate
		events    []Event
	)
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var err error
		aggregate, events, err = s.ExecuteTx(ctx, tx, ref, command)
		return err
	})
	if err != nil {
		return nil, nil, err
	}
	return aggregate, events, nil
}

// ExecuteTx 在调用方 GORM 事务中执行命令，保证业务写入和内核迁移原子提交。
func (s *GormStore) ExecuteTx(ctx context.Context, tx *gorm.DB, ref AggregateRef, command Command) (*Aggregate, []Event, error) {
	if s == nil || tx == nil || s.registry == nil {
		return nil, nil, errors.New("kernel store is not configured")
	}
	if err := validateRef(ref); err != nil {
		return nil, nil, err
	}
	if command.Type == "" {
		return nil, nil, ErrInvalidCommand
	}
	decider, ok := s.registry.Get(ref.Type)
	if !ok {
		return nil, nil, ErrDeciderNotFound
	}

	var record Aggregate
	err := tx.Where("tenant_id = ? AND aggregate_type = ? AND aggregate_key = ?",
		ref.TenantID, ref.Type, ref.Key).First(&record).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		initialBlob := json.RawMessage(`{}`)
		record = Aggregate{
			TenantID: ref.TenantID, Type: ref.Type, Key: ref.Key,
			State: decider.InitialState(), Blob: initialBlob, Version: 0,
		}
		created := tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&record)
		if created.Error != nil {
			return nil, nil, created.Error
		}
		if created.RowsAffected == 0 {
			if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
				Where("tenant_id = ? AND aggregate_type = ? AND aggregate_key = ?", ref.TenantID, ref.Type, ref.Key).
				First(&record).Error; err != nil {
				return nil, nil, err
			}
		}
	} else if err != nil {
		return nil, nil, err
	} else {
		// 已存在的聚合需要加行锁，之后按 version 做乐观更新。
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("tenant_id = ? AND aggregate_type = ? AND aggregate_key = ?", ref.TenantID, ref.Type, ref.Key).
			First(&record).Error; err != nil {
			return nil, nil, err
		}
	}

	aggregate := aggregateFromRecord(record)
	result, err := decider.Decide(ctx, aggregate, command)
	if err != nil {
		return nil, nil, err
	}
	if validator, ok := decider.(TransitionValidator); ok {
		if err := validator.ValidateTransition(aggregate.State, result.State); err != nil {
			return nil, nil, err
		}
	}
	nextBlob := result.Blob
	if len(nextBlob) == 0 {
		nextBlob = aggregate.Blob
	}
	if len(nextBlob) == 0 {
		nextBlob = json.RawMessage(`{}`)
	}
	nextVersion := record.Version + 1
	now := s.now()
	updated := tx.Model(&Aggregate{}).
		Where("id = ? AND version = ?", record.ID, record.Version).
		Updates(map[string]any{
			"state":      result.State,
			"state_blob": nextBlob,
			"version":    nextVersion,
			"updated_at": now,
		})
	if updated.Error != nil {
		return nil, nil, updated.Error
	}
	if updated.RowsAffected != 1 {
		return nil, nil, ErrAggregateConflict
	}

	for i, event := range result.Events {
		payload := event.Payload
		if len(payload) == 0 {
			payload = json.RawMessage(`{}`)
		}
		row := AggregateEventRecord{
			TenantID: ref.TenantID, AggregateID: record.ID, AggregateType: ref.Type,
			AggregateKey: ref.Key, AggregateVersion: nextVersion, EventIndex: int32(i),
			EventType: event.Type, FromState: aggregate.State, ToState: result.State,
			Payload: payload, CreatedAt: now,
		}
		if err := tx.Create(&row).Error; err != nil {
			return nil, nil, err
		}
	}
	for i, effect := range result.Effects {
		payload := effect.Payload
		if len(payload) == 0 {
			payload = json.RawMessage(`{}`)
		}
		row := EffectRecord{
			TenantID: ref.TenantID, AggregateID: record.ID, AggregateType: ref.Type,
			AggregateKey: ref.Key, AggregateVersion: nextVersion, EffectIndex: int32(i),
			EffectType: effect.Type, Payload: payload, State: EffectStatePending,
			Attempts: 0, AvailableAt: now, CreatedAt: now, UpdatedAt: now,
		}
		if err := tx.Create(&row).Error; err != nil {
			return nil, nil, err
		}
	}

	record.State = result.State
	record.Blob = nextBlob
	record.Version = nextVersion
	record.UpdatedAt = now
	aggregate = aggregateFromRecord(record)
	return &aggregate, append([]Event(nil), result.Events...), nil
}

// GetTx 在指定事务内读取聚合当前快照。
func (s *GormStore) GetTx(ctx context.Context, tx *gorm.DB, ref AggregateRef) (*Aggregate, error) {
	if s == nil || tx == nil {
		return nil, errors.New("kernel store is not configured")
	}
	if err := validateRef(ref); err != nil {
		return nil, err
	}
	var record Aggregate
	err := tx.WithContext(ctx).
		Where("tenant_id = ? AND aggregate_type = ? AND aggregate_key = ?", ref.TenantID, ref.Type, ref.Key).
		First(&record).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrAggregateNotFound
	}
	if err != nil {
		return nil, err
	}
	aggregate := aggregateFromRecord(record)
	return &aggregate, nil
}

// Get 读取聚合当前快照。
func (s *GormStore) Get(ctx context.Context, ref AggregateRef) (*Aggregate, error) {
	if s == nil || s.db == nil {
		return nil, errors.New("kernel store is not configured")
	}
	if err := validateRef(ref); err != nil {
		return nil, err
	}
	var record Aggregate
	err := s.db.WithContext(ctx).
		Where("tenant_id = ? AND aggregate_type = ? AND aggregate_key = ?", ref.TenantID, ref.Type, ref.Key).
		First(&record).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrAggregateNotFound
	}
	if err != nil {
		return nil, err
	}
	aggregate := aggregateFromRecord(record)
	return &aggregate, nil
}

// Events 按聚合版本和事件序号读取事件流。
func (s *GormStore) Events(ctx context.Context, aggregateID int64, limit int) ([]AggregateEventRecord, error) {
	if s == nil || s.db == nil {
		return nil, errors.New("kernel store is not configured")
	}
	if limit <= 0 || limit > 1000 {
		limit = 200
	}
	var rows []AggregateEventRecord
	err := s.db.WithContext(ctx).
		Where("aggregate_id = ?", aggregateID).
		Order("aggregate_version, event_index, id").
		Limit(limit).
		Find(&rows).Error
	return rows, err
}

func aggregateFromRecord(record Aggregate) Aggregate {
	if len(record.Blob) == 0 {
		record.Blob = json.RawMessage(`{}`)
	}
	return record
}
