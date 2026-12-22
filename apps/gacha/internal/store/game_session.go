package store

import (
	"context"
	"encoding/json"

	"lucky/pkg/utils/gamekit"

	"gorm.io/gorm"
)

const gameSessionModeGashapon = "gashapon"

var gashaponSessionKernel = gamekit.NewSessionKernel(
	gamekit.NewSessionDecider(gameSessionModeGashapon, GashaponOrderMachine, orderCreated),
)

// syncGashaponSession 维护吉祥赏在 game_sessions 的状态快照。
// game_sessions.state 是状态事实源；gashapon_orders 保存订单、票号和履约明细。
// 同时把状态同步到统一内核聚合与事件流，供跨玩法审计和后续副作用统一。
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
	if err := tx.WithContext(ctx).Exec(`INSERT INTO game_sessions
		(tenant_id, mode, request_id, user_id, pool_id, state, state_blob, version, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, 1, NOW(), NOW())
		ON DUPLICATE KEY UPDATE
			state=VALUES(state),
			state_blob=VALUES(state_blob),
			version=version+1,
			updated_at=NOW()`,
		tenant, gameSessionModeGashapon, order.RequestID, order.UserID, order.PoolID,
		state, string(blob)).Error; err != nil {
		return err
	}
	return gashaponSessionKernel.SyncStateTx(ctx, tx, tenant, gameSessionModeGashapon,
		order.RequestID, state, blob)
}

// ResyncGashaponSession 用 gashapon_orders 的旧状态做前向修复。
// game_sessions.state 是状态事实源：只有旧表状态领先且迁移合法时才推进投影，
// 旧表落后时保持投影不变，避免回退。
func (s *Store) ResyncGashaponSession(ctx context.Context, requestID string, projectionState int32) (bool, error) {
	tenant, err := tenantID(ctx)
	if err != nil {
		return false, err
	}
	var legacyStatus int32
	res := s.db.WithContext(ctx).Raw(`SELECT status FROM gashapon_orders
		WHERE tenant_id=? AND request_id=?`, tenant, requestID).Scan(&legacyStatus)
	if res.Error != nil {
		return false, res.Error
	}
	if res.RowsAffected == 0 {
		return false, ErrNotFound
	}
	if legacyStatus == projectionState || !CanTransitionGashaponOrder(projectionState, legacyStatus) {
		return false, nil
	}
	order, err := s.loadOrder(ctx, s.db, tenant, requestID, false)
	if err != nil {
		return false, err
	}
	if err := syncGashaponSession(ctx, s.db, tenant, order, legacyStatus); err != nil {
		return false, err
	}
	return true, nil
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
	if err := gashaponSessionKernel.TransitionTx(ctx, tx, tenant, gameSessionModeGashapon,
		order.RequestID, from, to, blob, "projection.transition", "gacha"); err != nil {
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
