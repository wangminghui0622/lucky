package gamekit

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"lucky/pkg/statekit"
	"lucky/pkg/utils/tenantctx"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var (
	ErrNotFound          = errors.New("game session not found")
	ErrConflict          = errors.New("game session conflict")
	ErrInvalidSession    = errors.New("invalid game session")
	ErrInvalidTransition = statekit.ErrInvalidTransition
)

type Session struct {
	ID        int64           `gorm:"column:id;primaryKey"`
	TenantID  int64           `gorm:"column:tenant_id"`
	Mode      string          `gorm:"column:mode"`
	RequestID string          `gorm:"column:request_id"`
	UserID    int64           `gorm:"column:user_id"`
	PoolID    int64           `gorm:"column:pool_id"`
	State     int32           `gorm:"column:state"`
	Blob      json.RawMessage `gorm:"column:state_blob"`
	Version   int64           `gorm:"column:version"`
	CreatedAt time.Time       `gorm:"column:created_at;autoCreateTime"`
	UpdatedAt time.Time       `gorm:"column:updated_at;autoUpdateTime"`
}

func (Session) TableName() string { return "game_sessions" }

type SessionInput struct {
	Mode      string
	RequestID string
	UserID    int64
	PoolID    int64
	State     int32
	Blob      json.RawMessage
}

type SessionStore struct {
	db *gorm.DB
}

func NewSessionStore(db *gorm.DB) *SessionStore {
	return &SessionStore{db: db}
}

func (s *SessionStore) Create(ctx context.Context, input SessionInput) (*Session, error) {
	tenant, err := tenantID(ctx)
	if err != nil {
		return nil, err
	}
	if input.Mode == "" || input.RequestID == "" || input.UserID <= 0 || input.PoolID <= 0 {
		return nil, ErrInvalidSession
	}
	if len(input.Blob) == 0 {
		input.Blob = json.RawMessage(`{}`)
	}
	session := &Session{
		TenantID: tenant, Mode: input.Mode, RequestID: input.RequestID,
		UserID: input.UserID, PoolID: input.PoolID, State: input.State,
		Blob: input.Blob, Version: 1,
	}
	if err := s.db.WithContext(ctx).Create(session).Error; err != nil {
		return nil, err
	}
	return session, nil
}

func (s *SessionStore) Get(ctx context.Context, mode string, sessionID int64) (*Session, error) {
	tenant, err := tenantID(ctx)
	if err != nil {
		return nil, err
	}
	var session Session
	res := s.db.WithContext(ctx).
		Where("tenant_id = ? AND mode = ? AND id = ?", tenant, mode, sessionID).
		First(&session)
	if errors.Is(res.Error, gorm.ErrRecordNotFound) {
		return nil, ErrNotFound
	}
	if res.Error != nil {
		return nil, res.Error
	}
	return &session, nil
}

// Transition 用 state + version 做乐观锁迁移。调用方必须在同一事务里
// 完成玩法自己的业务写入；本方法只负责会话状态和快照。
func (s *SessionStore) Transition(
	ctx context.Context,
	machine *statekit.Machine,
	mode string,
	sessionID int64,
	from int32,
	to int32,
	blob json.RawMessage,
	version int64,
) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		return s.TransitionTx(ctx, tx, machine, mode, sessionID, from, to, blob, version)
	})
}

// TransitionTx 在调用方事务内执行状态迁移，便于和玩法业务写入保持原子性。
func (s *SessionStore) TransitionTx(
	ctx context.Context,
	tx *gorm.DB,
	machine *statekit.Machine,
	mode string,
	sessionID int64,
	from int32,
	to int32,
	blob json.RawMessage,
	version int64,
) error {
	tenant, err := tenantID(ctx)
	if err != nil {
		return err
	}
	if machine == nil || !machine.Can(statekit.State(from), statekit.State(to)) {
		return ErrInvalidTransition
	}
	if len(blob) == 0 {
		blob = json.RawMessage(`{}`)
	}
	res := tx.Model(&Session{}).
		Where("tenant_id = ? AND mode = ? AND id = ? AND state = ? AND version = ?",
			tenant, mode, sessionID, from, version).
		Updates(map[string]any{
			"state":      to,
			"state_blob": blob,
			"version":    gorm.Expr("version + 1"),
			"updated_at": time.Now(),
		})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected != 1 {
		return ErrConflict
	}
	return nil
}

func (s *SessionStore) LockTx(ctx context.Context, tx *gorm.DB, mode string, sessionID int64) (*Session, error) {
	tenant, err := tenantID(ctx)
	if err != nil {
		return nil, err
	}
	var session Session
	res := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("tenant_id = ? AND mode = ? AND id = ?", tenant, mode, sessionID).
		First(&session)
	if errors.Is(res.Error, gorm.ErrRecordNotFound) {
		return nil, ErrNotFound
	}
	if res.Error != nil {
		return nil, res.Error
	}
	return &session, nil
}

func tenantID(ctx context.Context) (int64, error) {
	id, err := tenantctx.FromContext(ctx)
	if err != nil || id <= 0 {
		return 0, fmt.Errorf("%w: tenant required", ErrInvalidSession)
	}
	return id, nil
}
