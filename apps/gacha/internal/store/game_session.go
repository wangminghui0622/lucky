package store

import (
	"context"
	"encoding/json"

	"lucky/pkg/gamekit"

	"gorm.io/gorm"
)

const gameSessionModeGashapon = "gashapon"

// syncGashaponSession 在公共 game_sessions 表维护吉祥赏会话投影。
// 现有 gashapon_orders 仍是事实源；这里用于统一状态查看和后续 GameEngine 接入。
func syncGashaponSession(ctx context.Context, tx *gorm.DB, tenant int64, order *Order, state int32) error {
	if order == nil {
		return nil
	}
	blob, err := json.Marshal(map[string]any{
		"orderId":       order.ID,
		"requestId":     order.RequestID,
		"count":         order.Count,
		"amountFen":     order.AmountFen,
		"ticketStart":   order.TicketStart,
		"ticketEnd":     order.TicketEnd,
		"bucketNo":      order.BucketNo,
		"paymentId":     order.PaymentID,
		"paymentMethod": order.PaymentMethod,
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
		tenant, gameSessionModeGashapon, order.RequestID, order.UserID, order.PoolID,
		state, string(blob)).Error
}

// transitionGashaponSession 只允许从当前状态迁移；投影缺失时补建。
func transitionGashaponSession(ctx context.Context, tx *gorm.DB, tenant int64, order *Order, from, to int32) error {
	if order == nil {
		return nil
	}
	blob, err := json.Marshal(map[string]any{
		"orderId":       order.ID,
		"requestId":     order.RequestID,
		"count":         order.Count,
		"amountFen":     order.AmountFen,
		"ticketStart":   order.TicketStart,
		"ticketEnd":     order.TicketEnd,
		"bucketNo":      order.BucketNo,
		"paymentId":     order.PaymentID,
		"paymentMethod": order.PaymentMethod,
	})
	if err != nil {
		return err
	}
	res := tx.WithContext(ctx).Exec(`UPDATE game_sessions
		SET state=?, state_blob=?, version=version+1, updated_at=NOW()
		WHERE tenant_id=? AND mode=? AND request_id=? AND state=?`,
		to, string(blob), tenant, gameSessionModeGashapon, order.RequestID, from)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 1 {
		return gamekit.RecordTransitionTx(ctx, tx, tenant, gameSessionModeGashapon, order.RequestID,
			from, to, "projection.transition", "gacha")
	}
	// 历史订单没有投影时补建；重复调用由唯一键幂等处理。
	return syncGashaponSession(ctx, tx, tenant, order, to)
}
