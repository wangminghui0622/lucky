package infinite

import (
	"context"
	"encoding/json"

	"lucky/pkg/utils/gamekit"

	"gorm.io/gorm"
)

const gameSessionModeInfinite = "infinite"

var infiniteSessionKernel = gamekit.NewSessionKernel(
	gamekit.NewSessionDecider(gameSessionModeInfinite, InfiniteOrderMachine, orderCreated),
)

// syncInfiniteSession 维护无限赏在 game_sessions 的状态快照，并同步统一内核聚合。
// game_sessions.state 是状态事实源；infinite_orders.status 仅保留历史兼容。
func syncInfiniteSession(ctx context.Context, tx *gorm.DB, tenant, orderID, userID, poolID int64,
	requestID string, count int32, amountFen int64, state int32) error {
	blob, err := json.Marshal(map[string]any{
		"orderId":   orderID,
		"requestId": requestID,
		"count":     count,
		"amountFen": amountFen,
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
		tenant, gameSessionModeInfinite, requestID, userID, poolID, state, string(blob)).Error; err != nil {
		return err
	}
	return infiniteSessionKernel.SyncStateTx(ctx, tx, tenant, gameSessionModeInfinite,
		requestID, state, blob)
}

// ResyncInfiniteSession 用 infinite_orders 的旧状态做前向修复。
// game_sessions 是无限赏的状态事实源：只有旧表状态领先且迁移合法时才推进投影，
// 旧表落后时保持投影不变，避免回退。
func (s *Server) ResyncInfiniteSession(ctx context.Context, requestID string, projectionState int32) (bool, error) {
	tenant, err := tenantID(ctx)
	if err != nil {
		return false, err
	}
	var legacyStatus int32
	res := s.db.WithContext(ctx).Raw(`SELECT status FROM infinite_orders
		WHERE tenant_id=? AND request_id=?`, tenant, requestID).Scan(&legacyStatus)
	if res.Error != nil {
		return false, res.Error
	}
	if res.RowsAffected == 0 {
		return false, errNotFound
	}
	if legacyStatus == projectionState || !CanTransitionInfiniteOrder(projectionState, legacyStatus) {
		return false, nil
	}
	order, err := s.loadOrder(ctx, s.db, tenant, requestID)
	if err != nil {
		return false, err
	}
	if err := syncInfiniteSession(ctx, s.db, tenant, order.ID, order.UserID, order.PoolID,
		order.RequestID, order.Count, order.AmountFen, legacyStatus); err != nil {
		return false, err
	}
	return true, nil
}

// transitionInfiniteSession 只允许从当前状态迁移；投影缺失时补建。
func transitionInfiniteSession(ctx context.Context, tx *gorm.DB, tenant, orderID, userID, poolID int64,
	requestID string, count int32, amountFen int64, from, to int32) error {
	if !CanTransitionInfiniteOrder(from, to) {
		return errConflict
	}
	blob, err := json.Marshal(map[string]any{
		"orderId":   orderID,
		"requestId": requestID,
		"count":     count,
		"amountFen": amountFen,
	})
	if err != nil {
		return err
	}
	if err := infiniteSessionKernel.TransitionTx(ctx, tx, tenant, gameSessionModeInfinite,
		requestID, from, to, blob, "projection.transition", "gacha"); err != nil {
		return err
	}
	res := tx.WithContext(ctx).Exec(`UPDATE game_sessions
		SET state=?, state_blob=?, version=version+1, updated_at=NOW()
		WHERE tenant_id=? AND mode=? AND request_id=? AND state=?`,
		to, string(blob), tenant, gameSessionModeInfinite, requestID, from)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 1 {
		return gamekit.RecordTransitionTx(ctx, tx, tenant, gameSessionModeInfinite, requestID,
			from, to, "projection.transition", "gacha")
	}
	return syncInfiniteSession(ctx, tx, tenant, orderID, userID, poolID, requestID, count, amountFen, to)
}
