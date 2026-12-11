package match

import (
	"context"
	"encoding/json"

	matchpb "lucky/apps/gacha/match"
	"lucky/pkg/utils/tenantctx"
)

// ExpireStaleSessions 自动跳过长时间未更新的对对碰会话。
// 会话状态以 game_sessions 为准；跳过沿用 SkipMatch 的校验和迁移历史。
func (s *Server) ExpireStaleSessions(ctx context.Context, idleMinutes, limit int) (int, error) {
	if idleMinutes <= 0 {
		idleMinutes = 24 * 60
	}
	if limit <= 0 || limit > 1000 {
		limit = 200
	}
	var rows []struct {
		TenantID  int64  `gorm:"column:tenant_id"`
		UserID    int64  `gorm:"column:user_id"`
		RequestID string `gorm:"column:request_id"`
		Blob      []byte `gorm:"column:state_blob"`
	}
	if err := s.db.WithContext(ctx).Raw(`SELECT tenant_id, user_id, request_id, state_blob
		FROM game_sessions
		WHERE mode='match' AND state NOT IN (?, ?)
		  AND updated_at < NOW() - INTERVAL ? MINUTE
		ORDER BY updated_at
		LIMIT ?`, MatchSessionCompleted, MatchSessionExpired, idleMinutes, limit).Scan(&rows).Error; err != nil {
		return 0, err
	}
	expired := 0
	for _, row := range rows {
		var blob struct {
			SessionID int64 `json:"sessionId"`
		}
		if err := json.Unmarshal(row.Blob, &blob); err != nil || blob.SessionID <= 0 {
			continue
		}
		tenantCtx := tenantctx.WithTenant(ctx, row.TenantID)
		if _, err := s.SkipMatch(tenantCtx, &matchpb.SkipMatchRequest{
			SessionId: blob.SessionID,
			UserId:    row.UserID,
		}); err != nil {
			continue
		}
		expired++
	}
	return expired, nil
}
