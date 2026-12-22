package match

import (
	"context"
	"encoding/json"

	"lucky/pkg/utils/gamekit"

	"gorm.io/gorm"
)

const gameSessionModeMatch = "match"

var matchSessionKernel = gamekit.NewSessionKernel(
	gamekit.NewSessionDecider(gameSessionModeMatch, SessionMachine, MatchSessionAwaitingDestiny),
)

// syncMatchSession 维护对对碰在 game_sessions 的状态快照，并同步统一内核聚合。
// game_sessions.state 是状态事实源；match_sessions.state 保留历史兼容。
func syncMatchSession(ctx context.Context, tx *gorm.DB, tenant int64, session *sessionRow, state int32) error {
	if session == nil {
		return nil
	}
	blob, err := json.Marshal(map[string]any{
		"sessionId":       session.ID,
		"requestId":       session.RequestID,
		"purchasedRounds": session.PurchasedRounds,
		"totalPairCount":  session.TotalPairCount,
		"currentRoundNo":  session.CurrentRoundNo,
		"destinyPattern":  session.DestinyPattern,
	})
	if err != nil {
		return err
	}
	if err := tx.WithContext(ctx).Exec(`INSERT INTO game_sessions
		(tenant_id, mode, request_id, user_id, pool_id, state, state_blob, version, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, 1, NOW(), NOW())
		ON DUPLICATE KEY UPDATE
			state=VALUES(state),
			state_blob=VALUES(state_blob),
			version=version+1,
			updated_at=NOW()`,
		tenant, gameSessionModeMatch, session.RequestID, session.UserID, session.PoolID,
		state, string(blob)).Error; err != nil {
		return err
	}
	return matchSessionKernel.SyncStateTx(ctx, tx, tenant, gameSessionModeMatch,
		session.RequestID, state, blob)
}

func transitionMatchSession(ctx context.Context, tx *gorm.DB, tenant int64, session *sessionRow, from, to int32) error {
	if session == nil {
		return nil
	}
	blob, err := json.Marshal(map[string]any{
		"sessionId":       session.ID,
		"requestId":       session.RequestID,
		"purchasedRounds": session.PurchasedRounds,
		"totalPairCount":  session.TotalPairCount,
		"currentRoundNo":  session.CurrentRoundNo,
		"destinyPattern":  session.DestinyPattern,
	})
	if err != nil {
		return err
	}
	if err := matchSessionKernel.TransitionTx(ctx, tx, tenant, gameSessionModeMatch,
		session.RequestID, from, to, blob, "projection.transition", "gacha"); err != nil {
		return err
	}
	res := tx.WithContext(ctx).Exec(`UPDATE game_sessions
		SET state=?, state_blob=?, version=version+1, updated_at=NOW()
		WHERE tenant_id=? AND mode=? AND request_id=? AND state=?`,
		to, string(blob), tenant, gameSessionModeMatch, session.RequestID, from)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 1 {
		return gamekit.RecordTransitionTx(ctx, tx, tenant, gameSessionModeMatch, session.RequestID,
			from, to, "projection.transition", "gacha")
	}
	return syncMatchSession(ctx, tx, tenant, session, to)
}

// ResyncMatchSession 用 match_sessions 的旧状态做前向修复。
// game_sessions.state 是对对碰的状态事实源：只有旧表状态领先且迁移合法时才推进投影。
func (s *Server) ResyncMatchSession(ctx context.Context, requestID string, projectionState int32) (bool, error) {
	tenant, err := tenantID(ctx)
	if err != nil {
		return false, err
	}
	var legacyState int32
	res := s.db.WithContext(ctx).Raw(`SELECT state FROM match_sessions
		WHERE tenant_id=? AND request_id=?`, tenant, requestID).Scan(&legacyState)
	if res.Error != nil {
		return false, res.Error
	}
	if res.RowsAffected == 0 {
		return false, errNotFound
	}
	if legacyState == projectionState || !CanTransitionSession(projectionState, legacyState) {
		return false, nil
	}
	sess, err := s.loadSessionByRequest(ctx, s.db, tenant, requestID)
	if err != nil {
		return false, err
	}
	if err := syncMatchSession(ctx, s.db, tenant, sess, legacyState); err != nil {
		return false, err
	}
	return true, nil
}
