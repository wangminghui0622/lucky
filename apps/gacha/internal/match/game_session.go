package match

import (
	"context"
	"encoding/json"

	"lucky/pkg/gamekit"

	"gorm.io/gorm"
)

const gameSessionModeMatch = "match"

// syncMatchSession 在公共 game_sessions 表维护对对碰会话投影。
// match_sessions 仍是事实源；投影用于统一状态查看和后续后台能力。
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
	return tx.WithContext(ctx).Exec(`INSERT INTO game_sessions
		(tenant_id, mode, request_id, user_id, pool_id, state, state_blob, version, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, 1, NOW(), NOW())
		ON DUPLICATE KEY UPDATE
			state=VALUES(state),
			state_blob=VALUES(state_blob),
			version=version+1,
			updated_at=NOW()`,
		tenant, gameSessionModeMatch, session.RequestID, session.UserID, session.PoolID,
		state, string(blob)).Error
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

// ResyncMatchSession 按 match_sessions 事实源修复投影。
func (s *Server) ResyncMatchSession(ctx context.Context, requestID string, projectionState int32) (bool, error) {
	tenant, err := tenantID(ctx)
	if err != nil {
		return false, err
	}
	sess, err := s.loadSessionByRequest(ctx, s.db, tenant, requestID)
	if err != nil {
		return false, err
	}
	if sess.State == projectionState {
		return false, nil
	}
	if err := syncMatchSession(ctx, s.db, tenant, sess, sess.State); err != nil {
		return false, err
	}
	return true, nil
}

func transitionMatchSessionBySessionID(ctx context.Context, tx *gorm.DB, tenant, sessionID int64, to int32) error {
	var current struct {
		RequestID string
		State     int32
	}
	res := tx.WithContext(ctx).Raw(`SELECT gs.request_id, gs.state
		FROM game_sessions gs
		JOIN match_sessions s ON s.tenant_id=gs.tenant_id AND s.request_id=gs.request_id
		WHERE gs.tenant_id=? AND gs.mode=? AND s.id=?`,
		tenant, gameSessionModeMatch, sessionID).Scan(&current)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return nil
	}
	upd := tx.WithContext(ctx).Exec(`UPDATE game_sessions gs
		JOIN match_sessions s ON s.tenant_id=gs.tenant_id AND s.request_id=gs.request_id
		SET gs.state=?, gs.version=gs.version+1, gs.updated_at=NOW()
		WHERE gs.tenant_id=? AND gs.mode=? AND s.id=?`,
		to, tenant, gameSessionModeMatch, sessionID)
	if upd.Error != nil {
		return upd.Error
	}
	if upd.RowsAffected == 0 {
		return nil
	}
	return gamekit.RecordTransitionTx(ctx, tx, tenant, gameSessionModeMatch, current.RequestID,
		current.State, to, "projection.transition", "gacha")
}
