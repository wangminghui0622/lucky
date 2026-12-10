package infinite

import (
	"context"
	"encoding/json"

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
