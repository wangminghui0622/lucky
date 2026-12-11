package gamekit

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"lucky/pkg/utils/statekit"
	"strings"
	"sync"
	"time"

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

type TransitionLog struct {
	ID        int64     `gorm:"column:id"`
	TenantID  int64     `gorm:"column:tenant_id"`
	Mode      string    `gorm:"column:mode"`
	SessionID int64     `gorm:"column:session_id"`
	RequestID string    `gorm:"column:request_id"`
	FromState int32     `gorm:"column:from_state"`
	ToState   int32     `gorm:"column:to_state"`
	Event     string    `gorm:"column:event"`
	Actor     string    `gorm:"column:actor"`
	CreatedAt time.Time `gorm:"column:created_at"`
}

func (TransitionLog) TableName() string { return "game_session_transitions" }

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
	if err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(session).Error; err != nil {
			return err
		}
		return RecordCreationTx(ctx, tx, tenant, input.Mode, input.RequestID, input.State, "create", "gamekit")
	}); err != nil {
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

// GetByRequest 按玩法 + 业务请求 ID 读取会话，供引擎适配层使用。
func (s *SessionStore) GetByRequest(ctx context.Context, mode, requestID string) (*Session, error) {
	tenant, err := tenantID(ctx)
	if err != nil {
		return nil, err
	}
	var session Session
	res := s.db.WithContext(ctx).
		Where("tenant_id = ? AND mode = ? AND request_id = ?", tenant, mode, requestID).
		First(&session)
	if errors.Is(res.Error, gorm.ErrRecordNotFound) {
		return nil, ErrNotFound
	}
	if res.Error != nil {
		return nil, res.Error
	}
	return &session, nil
}

// GetByID 按会话主键读取，供后台状态中心使用。
func (s *SessionStore) GetByID(ctx context.Context, sessionID int64) (*Session, error) {
	tenant, err := tenantID(ctx)
	if err != nil {
		return nil, err
	}
	var session Session
	res := s.db.WithContext(ctx).
		Where("tenant_id = ? AND id = ?", tenant, sessionID).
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
	return s.TransitionTxWithEvent(ctx, tx, machine, mode, sessionID, from, to, blob, version, "", "gamekit")
}

func (s *SessionStore) TransitionTxWithEvent(
	ctx context.Context,
	tx *gorm.DB,
	machine *statekit.Machine,
	mode string,
	sessionID int64,
	from int32,
	to int32,
	blob json.RawMessage,
	version int64,
	event, actor string,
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
	session, err := s.LockTx(ctx, tx, mode, sessionID)
	if err != nil {
		return err
	}
	if session.Version != version || session.State != from {
		return ErrConflict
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
	return tx.Create(&TransitionLog{
		TenantID: tenant, Mode: mode, SessionID: sessionID, RequestID: session.RequestID,
		FromState: from, ToState: to, Event: event, Actor: actor,
	}).Error
}

func (s *SessionStore) ListTransitions(ctx context.Context, mode string, sessionID int64, limit int) ([]TransitionLog, error) {
	tenant, err := tenantID(ctx)
	if err != nil {
		return nil, err
	}
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	var rows []TransitionLog
	err = s.db.WithContext(ctx).
		Where("tenant_id = ? AND mode = ? AND session_id = ?", tenant, mode, sessionID).
		Order("id DESC").
		Limit(limit).
		Find(&rows).Error
	return rows, err
}

// CleanupTransitions 分批删除超过保留期的迁移历史。表会随玩法长期增长，
// 由 worker 定期清理；审计要求更久时可调大 cutoff。
func (s *SessionStore) CleanupTransitions(ctx context.Context, cutoff time.Time, batch, maxBatches int) (int64, error) {
	if batch <= 0 || batch > 5000 {
		batch = 1000
	}
	if maxBatches <= 0 {
		maxBatches = 50
	}
	var total int64
	for i := 0; i < maxBatches; i++ {
		res := s.db.WithContext(ctx).Exec(`DELETE FROM game_session_transitions
			WHERE created_at < ? LIMIT ?`, cutoff, batch)
		if res.Error != nil {
			return total, res.Error
		}
		total += res.RowsAffected
		if res.RowsAffected < int64(batch) {
			break
		}
	}
	return total, nil
}

// sessionTerminalStates 保存各玩法已终结的状态，供后台“卡单”筛选使用。
// 新玩法接入 game_sessions 时通过 RegisterTerminalStates 登记终态。
var (
	sessionTerminalStates = map[string][]int32{
		"gashapon": {4, 5, 6, 7, 8, 9}, // DRAWN/GRANTED/CLOSED/EXPIRED/REFUNDED/FAILED
		"infinite": {4, 5, 6, 7, 8, 9},
		"match":    {3, 4}, // COMPLETED/EXPIRED
	}
	sessionTerminalMu sync.RWMutex
)

// RegisterTerminalStates 登记或覆盖某个玩法的终态集合。
func RegisterTerminalStates(mode string, states ...int32) {
	if mode == "" || len(states) == 0 {
		return
	}
	copied := append([]int32(nil), states...)
	sessionTerminalMu.Lock()
	sessionTerminalStates[mode] = copied
	sessionTerminalMu.Unlock()
}

func IsTerminalSessionState(mode string, state int32) bool {
	sessionTerminalMu.RLock()
	defer sessionTerminalMu.RUnlock()
	for _, terminal := range sessionTerminalStates[mode] {
		if terminal == state {
			return true
		}
	}
	return false
}

type SessionFilter struct {
	Mode          string
	State         *int32
	RequestID     string
	UserID        int64
	PoolID        int64
	StuckOnly     bool
	UpdatedBefore time.Time
	Offset        int
	Limit         int
}

type SessionPage struct {
	Sessions []Session
	Total    int64
}

// RecordTransitionTx 在玩法投影更新后补写一条迁移历史。
// 会话投影不存在时插入 0 行，不产生历史。
func RecordTransitionTx(ctx context.Context, tx *gorm.DB, tenant int64, mode, requestID string,
	from, to int32, event, actor string) error {
	return tx.WithContext(ctx).Exec(`INSERT INTO game_session_transitions
		(tenant_id, mode, session_id, request_id, from_state, to_state, event, actor, created_at)
		SELECT tenant_id, mode, id, request_id, ?, ?, ?, ?, NOW()
		FROM game_sessions
		WHERE tenant_id=? AND mode=? AND request_id=?`,
		from, to, event, actor, tenant, mode, requestID).Error
}

// RecordCreationTx 为新建会话写入 from_state=-1 的创建历史。
// 只应在 game_sessions 行刚创建时调用，避免重复记录。
func RecordCreationTx(ctx context.Context, tx *gorm.DB, tenant int64, mode, requestID string,
	state int32, event, actor string) error {
	return tx.WithContext(ctx).Exec(`INSERT INTO game_session_transitions
		(tenant_id, mode, session_id, request_id, from_state, to_state, event, actor, created_at)
		SELECT tenant_id, mode, id, request_id, -1, ?, ?, ?, NOW()
		FROM game_sessions
		WHERE tenant_id=? AND mode=? AND request_id=?`,
		state, event, actor, tenant, mode, requestID).Error
}

// List 供后台状态中心分页查询会话。
// StuckOnly 只筛选超时未更新且未处于终态的会话。
func (s *SessionStore) List(ctx context.Context, filter SessionFilter) (*SessionPage, error) {
	tenant, err := tenantID(ctx)
	if err != nil {
		return nil, err
	}
	if filter.Limit <= 0 || filter.Limit > 200 {
		filter.Limit = 20
	}
	if filter.Offset < 0 {
		filter.Offset = 0
	}
	q := s.db.WithContext(ctx).Model(&Session{}).Where("tenant_id = ?", tenant)
	if filter.Mode != "" {
		q = q.Where("mode = ?", filter.Mode)
	}
	if filter.State != nil {
		q = q.Where("state = ?", *filter.State)
	}
	if filter.RequestID != "" {
		q = q.Where("request_id = ?", filter.RequestID)
	}
	if filter.UserID > 0 {
		q = q.Where("user_id = ?", filter.UserID)
	}
	if filter.PoolID > 0 {
		q = q.Where("pool_id = ?", filter.PoolID)
	}
	if filter.StuckOnly {
		if filter.UpdatedBefore.IsZero() {
			filter.UpdatedBefore = time.Now().Add(-30 * time.Minute)
		}
		q = q.Where("updated_at < ?", filter.UpdatedBefore)
		var clauses []string
		var args []any
		sessionTerminalMu.RLock()
		for mode, states := range sessionTerminalStates {
			if filter.Mode != "" && filter.Mode != mode {
				continue
			}
			clauses = append(clauses, "(mode = ? AND state IN ?)")
			args = append(args, mode, states)
		}
		sessionTerminalMu.RUnlock()
		if len(clauses) > 0 {
			q = q.Where("NOT ("+strings.Join(clauses, " OR ")+")", args...)
		}
	}
	var total int64
	if err := q.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		return nil, err
	}
	var rows []Session
	if err := q.Order("updated_at DESC, id DESC").
		Offset(filter.Offset).Limit(filter.Limit).
		Find(&rows).Error; err != nil {
		return nil, err
	}
	return &SessionPage{Sessions: rows, Total: total}, nil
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
