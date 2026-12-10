package infinite

import (
	"context"
	"encoding/json"

	"lucky/pkg/gamekit"

	"gorm.io/gorm"
)

const gameSessionModeInfinite = "infinite"

// syncInfiniteSession 在公共 game_sessions 表维护无限赏会话投影。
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
	return tx.WithContext(ctx).Exec(`INSERT INTO game_sessions
		(tenant_id, mode, request_id, user_id, pool_id, state, state_blob, version, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, 1, NOW(), NOW())
		ON DUPLICATE KEY UPDATE
			state=VALUES(state),
			state_blob=VALUES(state_blob),
			version=version+1,
			updated_at=NOW()`,
		tenant, gameSessionModeInfinite, requestID, userID, poolID, state, string(blob)).Error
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
