package match

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	matchpb "lucky/apps/gacha/match"

	"gorm.io/gorm"
)

const (
	matchKingDefaultRewardCenti = int64(139) // 1.39 吉祥值/抽，单位 0.01 吉祥值
	matchKingReignActive        = int32(0)
	matchKingReignSettled       = int32(1)
	matchKingRewardPending      = int32(0)
	matchKingRewardGranted      = int32(1)
	matchKingRewardFailed       = int32(2)
)

type kingStateRow struct {
	TenantID      int64      `gorm:"column:tenant_id"`
	PoolID        int64      `gorm:"column:pool_id"`
	PoolVersion   int32      `gorm:"column:pool_version"`
	DrawSeq       int64      `gorm:"column:draw_seq"`
	KingUserID    int64      `gorm:"column:king_user_id"`
	KingSessionID int64      `gorm:"column:king_session_id"`
	KingStartDraw int64      `gorm:"column:king_start_draw"`
	KingStartedAt *time.Time `gorm:"column:king_started_at"`
	Version       int64      `gorm:"column:version"`
}

type kingReignRow struct {
	ID                 int64      `gorm:"column:id"`
	TenantID           int64      `gorm:"column:tenant_id"`
	PoolID             int64      `gorm:"column:pool_id"`
	PoolVersion        int32      `gorm:"column:pool_version"`
	UserID             int64      `gorm:"column:user_id"`
	SessionID          int64      `gorm:"column:session_id"`
	StartDraw          int64      `gorm:"column:start_draw"`
	EndDraw            int64      `gorm:"column:end_draw"`
	DrawCount          int64      `gorm:"column:draw_count"`
	RewardPerDrawCenti int64      `gorm:"column:reward_per_draw_centi"`
	RewardCentiPoints  int64      `gorm:"column:reward_centi_points"`
	CreditedPoints     int64      `gorm:"column:credited_points"`
	Status             int32      `gorm:"column:status"`
	RewardStatus       int32      `gorm:"column:reward_status"`
	StartedAt          time.Time  `gorm:"column:started_at"`
	EndedAt            *time.Time `gorm:"column:ended_at"`
}

type kingRewardEvent struct {
	ReignID           int64  `json:"reignId"`
	UserID            int64  `json:"userId"`
	Points            int64  `json:"points"`
	RewardCentiPoints int64  `json:"rewardCentiPoints"`
	Reason            string `json:"reason"`
}

// kingRules 返回赏池的吉王赏档位（0=自动取最高档）和每抽奖励（0.01 吉祥值）。
// 兼容后台历史数据把数字写成字符串的情况。
func kingRules(rulesJSON string) (int32, int64) {
	var r struct {
		KingPrizeTotalPairCount json.RawMessage `json:"kingPrizeTotalPairCount"`
		KingRewardCentiPoints   json.RawMessage `json:"kingRewardCentiPoints"`
	}
	_ = json.Unmarshal([]byte(rulesJSON), &r)
	parse := func(raw json.RawMessage) int64 {
		text := strings.Trim(strings.TrimSpace(string(raw)), `"`)
		if text == "" || text == "null" {
			return 0
		}
		value, _ := strconv.ParseInt(text, 10, 64)
		return value
	}
	tier := parse(r.KingPrizeTotalPairCount)
	if tier < 0 {
		tier = 0
	}
	reward := parse(r.KingRewardCentiPoints)
	if reward <= 0 {
		reward = matchKingDefaultRewardCenti
	}
	return int32(tier), reward
}

// validateKingEconomics 按最保守口径（1 吉祥值最多兑 1 元）校验单抽奖励必须低于赏池售价，
// 避免低价赏池出现“每抽奖励高于售价”的确定性亏损。
func validateKingEconomics(configJSON string, priceFen int64) error {
	_, reward := kingRules(configJSON)
	if priceFen > 0 && reward >= priceFen {
		return fmt.Errorf("%w: king reward must be below pool price (reward=%d centi-points, price=%d fen)",
			errInvalid, reward, priceFen)
	}
	return nil
}

func resolveKingPrizeTier(tx *gorm.DB, tenant, poolID int64, configured int32) (int32, error) {
	if configured > 0 {
		return configured, nil
	}
	var tier int32
	res := tx.Raw(`SELECT COALESCE(MAX(total_pair_count), -1) FROM match_prizes
		WHERE tenant_id=? AND pool_id=? AND prize_kind<>?`, tenant, poolID, matchpb.PrizeKind_PRIZE_KIND_NONE).Scan(&tier)
	if res.Error != nil {
		return 0, res.Error
	}
	return tier, nil
}

// applyKing 推进赏池抽数；当本局命中吉王赏时结算上一任吉王并开启新任期。
// prizeTotalPairs 为 -1 表示本局未命中任何奖档。
func (s *Server) applyKing(ctx context.Context, tx *gorm.DB, tenant int64, session *sessionRow, prizeTotalPairs int32) error {
	prizeTier, rewardPerDraw := kingRules(session.RulesJSON)
	designatedTier, err := resolveKingPrizeTier(tx, tenant, session.PoolID, prizeTier)
	if err != nil {
		return err
	}

	if err := tx.Exec(`INSERT INTO match_king_states
		(tenant_id, pool_id, pool_version, draw_seq, king_user_id, king_session_id,
		 king_start_draw, king_started_at, version, created_at, updated_at)
		VALUES (?, ?, ?, 1, 0, 0, 0, NULL, 1, NOW(), NOW())
		ON DUPLICATE KEY UPDATE draw_seq=draw_seq+1, pool_version=VALUES(pool_version), updated_at=NOW()`,
		tenant, session.PoolID, session.PoolVersion).Error; err != nil {
		return err
	}
	var state kingStateRow
	res := tx.Raw(`SELECT tenant_id, pool_id, pool_version, draw_seq, king_user_id, king_session_id,
		king_start_draw, king_started_at, version
		FROM match_king_states
		WHERE tenant_id=? AND pool_id=? FOR UPDATE`,
		tenant, session.PoolID).Scan(&state)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return errConflict
	}

	// 本局没有命中吉王赏：只累计抽数，当前吉王的收益区间自然增长。
	if designatedTier < 0 || prizeTotalPairs != designatedTier {
		return nil
	}

	if state.KingUserID > 0 {
		if err := s.settleKingReign(ctx, tx, tenant, &state, rewardPerDraw); err != nil {
			return err
		}
	}

	insert := tx.Exec(`INSERT INTO match_king_reigns
		(tenant_id, pool_id, pool_version, user_id, session_id, start_draw,
		 reward_per_draw_centi, status, reward_status, started_at, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, NOW(), NOW(), NOW())
		ON DUPLICATE KEY UPDATE id=id`,
		tenant, session.PoolID, session.PoolVersion, session.UserID, session.ID, state.DrawSeq,
		rewardPerDraw, matchKingReignActive, matchKingRewardPending)
	if insert.Error != nil {
		return insert.Error
	}

	updated := tx.Exec(`UPDATE match_king_states
		SET king_user_id=?, king_session_id=?, king_start_draw=?, king_started_at=NOW(),
			version=version+1, updated_at=NOW()
		WHERE tenant_id=? AND pool_id=? AND version=?`,
		session.UserID, session.ID, state.DrawSeq,
		tenant, session.PoolID, state.Version)
	if updated.Error != nil {
		return updated.Error
	}
	if updated.RowsAffected != 1 {
		return errConflict
	}
	return nil
}

// settleKingReign 结算当前吉王：区间抽数 × 每抽奖励，收益进入吉祥值钱包。
func (s *Server) settleKingReign(ctx context.Context, tx *gorm.DB, tenant int64, state *kingStateRow, fallbackReward int64) error {
	// 先锁吉祥值进位行，再锁任期行，避免不同赏池同时结算同一用户时
	// 出现 reign -> carry 与 carry -> reign 的锁顺序反转。
	carry, err := lockKingCarry(tx, tenant, state.KingUserID)
	if err != nil {
		return err
	}
	var reign kingReignRow
	res := tx.Raw(`SELECT id, tenant_id, pool_id, pool_version, user_id, session_id, start_draw,
		end_draw, draw_count, reward_per_draw_centi, reward_centi_points, credited_points,
		status, reward_status, started_at, ended_at
		FROM match_king_reigns
		WHERE tenant_id=? AND pool_id=? AND status=?
		ORDER BY id DESC LIMIT 1 FOR UPDATE`,
		tenant, state.PoolID, matchKingReignActive).Scan(&reign)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		// 状态表有王但任期表缺失，直接开启新任期，避免阻塞新王。
		return nil
	}
	if reign.UserID != state.KingUserID {
		return errConflict
	}

	interval := state.DrawSeq - reign.StartDraw
	if interval < 0 {
		return errInvalid
	}
	rewardPerDraw := reign.RewardPerDrawCenti
	if rewardPerDraw <= 0 {
		rewardPerDraw = fallbackReward
	}
	if rewardPerDraw > 0 && interval > math.MaxInt64/rewardPerDraw {
		return errInvalid
	}
	rewardCenti := interval * rewardPerDraw

	creditPoints, _, err := creditKingRewardLocked(tx, tenant, reign.UserID, carry, rewardCenti)
	if err != nil {
		return err
	}
	rewardStatus := matchKingRewardGranted
	if creditPoints > 0 {
		rewardStatus = matchKingRewardPending
	}
	updated := tx.Exec(`UPDATE match_king_reigns
		SET end_draw=?, draw_count=?, reward_centi_points=?, credited_points=?,
			status=?, reward_status=?, ended_at=NOW(), updated_at=NOW()
		WHERE tenant_id=? AND id=? AND status=?`,
		state.DrawSeq, interval, rewardCenti, creditPoints,
		matchKingReignSettled, rewardStatus, tenant, reign.ID, matchKingReignActive)
	if updated.Error != nil {
		return updated.Error
	}
	if updated.RowsAffected != 1 {
		return errConflict
	}

	if creditPoints <= 0 {
		return nil
	}
	payload := kingRewardEvent{
		ReignID:           reign.ID,
		UserID:            reign.UserID,
		Points:            creditPoints,
		RewardCentiPoints: rewardCenti,
		Reason:            "memory match king reward",
	}
	return s.saveOutbox(ctx, tx, tenant,
		fmt.Sprintf("match.king.reward:%d", reign.ID),
		fmt.Sprintf("%d", reign.SessionID), "match.king.reward", payload)
}

// creditKingReward 把 0.01 吉祥值精度的收益换算成整数吉祥值入账，并保留进位余额。
// 供测试和单点调用使用；事务内先锁 carry 再锁 reign 时应使用 lockKingCarry + creditKingRewardLocked。
func creditKingReward(tx *gorm.DB, tenant, userID, rewardCenti int64) (int64, int64, error) {
	carry, err := lockKingCarry(tx, tenant, userID)
	if err != nil {
		return 0, 0, err
	}
	return creditKingRewardLocked(tx, tenant, userID, carry, rewardCenti)
}

// lockKingCarry 创建并锁定用户的吉祥值进位行，返回当前进位余额。
// 所有吉王结算必须先调用本函数，再锁任期行，保证跨赏池锁顺序一致。
func lockKingCarry(tx *gorm.DB, tenant, userID int64) (int64, error) {
	if err := tx.Exec(`INSERT INTO match_king_reward_carry
		(tenant_id, user_id, remainder_centi, version, created_at, updated_at)
		VALUES (?, ?, 0, 1, NOW(), NOW())
		ON DUPLICATE KEY UPDATE updated_at=updated_at`, tenant, userID).Error; err != nil {
		return 0, err
	}
	var carry int64
	if err := tx.Raw(`SELECT remainder_centi FROM match_king_reward_carry
		WHERE tenant_id=? AND user_id=? FOR UPDATE`, tenant, userID).Scan(&carry).Error; err != nil {
		return 0, err
	}
	return carry, nil
}

// creditKingRewardLocked 在 carry 行已锁定的前提下更新进位余额。
func creditKingRewardLocked(tx *gorm.DB, tenant, userID, carry, rewardCenti int64) (int64, int64, error) {
	if rewardCenti < 0 {
		rewardCenti = 0
	}
	if carry > 0 && rewardCenti > math.MaxInt64-carry {
		return 0, 0, errInvalid
	}
	total := carry + rewardCenti
	credit := (total + 50) / 100
	if credit < 0 {
		credit = 0
	}
	remainder := total - credit*100
	if err := tx.Exec(`UPDATE match_king_reward_carry
		SET remainder_centi=?, version=version+1, updated_at=NOW()
		WHERE tenant_id=? AND user_id=?`, remainder, tenant, userID).Error; err != nil {
		return 0, 0, err
	}
	return credit, remainder, nil
}

func (s *Server) GetKing(ctx context.Context, in *matchpb.GetKingRequest) (*matchpb.GetKingResponse, error) {
	tenant, err := tenantID(ctx)
	if err != nil {
		return nil, err
	}
	if in.PoolId <= 0 {
		return nil, errInvalid
	}
	out := &matchpb.GetKingResponse{RewardCentiPointsPerDraw: matchKingDefaultRewardCenti}
	var state kingStateRow
	res := s.db.WithContext(ctx).Raw(`SELECT tenant_id, pool_id, pool_version, draw_seq, king_user_id,
		king_session_id, king_start_draw, king_started_at, version
		FROM match_king_states WHERE tenant_id=? AND pool_id=? LIMIT 1`, tenant, in.PoolId).Scan(&state)
	if res.Error != nil {
		return nil, res.Error
	}
	if res.RowsAffected == 0 {
		return out, nil
	}
	out.TotalDraws = state.DrawSeq

	var reign kingReignRow
	reignRes := s.db.WithContext(ctx).Raw(`SELECT id, tenant_id, pool_id, pool_version, user_id, session_id,
		start_draw, end_draw, draw_count, reward_per_draw_centi, reward_centi_points, credited_points,
		status, reward_status, started_at, ended_at
		FROM match_king_reigns
		WHERE tenant_id=? AND pool_id=? AND status=?
		ORDER BY id DESC LIMIT 1`,
		tenant, state.PoolID, matchKingReignActive).Scan(&reign)
	if reignRes.Error != nil {
		return nil, reignRes.Error
	}
	if reignRes.RowsAffected > 0 {
		out.RewardCentiPointsPerDraw = reign.RewardPerDrawCenti
		if out.RewardCentiPointsPerDraw <= 0 {
			out.RewardCentiPointsPerDraw = matchKingDefaultRewardCenti
		}
	}

	if state.KingUserID <= 0 {
		return out, nil
	}
	out.Exists = true
	out.UserId = state.KingUserID
	out.SessionId = state.KingSessionID
	out.StartDraw = state.KingStartDraw
	if state.KingStartedAt != nil {
		out.StartedAt = state.KingStartedAt.Unix()
	}
	pending := state.DrawSeq - state.KingStartDraw
	if pending < 0 {
		pending = 0
	}
	out.PendingDrawCount = pending
	if out.RewardCentiPointsPerDraw > 0 && pending > math.MaxInt64/out.RewardCentiPointsPerDraw {
		return nil, errInvalid
	}
	out.PendingRewardCentiPoints = pending * out.RewardCentiPointsPerDraw
	return out, nil
}

func (s *Server) ListKingHistory(ctx context.Context, in *matchpb.ListKingHistoryRequest) (*matchpb.ListKingHistoryResponse, error) {
	tenant, err := tenantID(ctx)
	if err != nil {
		return nil, err
	}
	if in.PoolId <= 0 {
		return nil, errInvalid
	}
	limit := int(in.PageSize)
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	offset := parseOffset(in.PageToken)

	var total int64
	if err := s.db.WithContext(ctx).Raw(`SELECT COUNT(*) FROM match_king_reigns
		WHERE tenant_id=? AND pool_id=?`, tenant, in.PoolId).Scan(&total).Error; err != nil {
		return nil, err
	}
	var rows []kingReignRow
	if err := s.db.WithContext(ctx).Raw(`SELECT id, tenant_id, pool_id, pool_version, user_id, session_id,
		start_draw, end_draw, draw_count, reward_per_draw_centi, reward_centi_points, credited_points,
		status, reward_status, started_at, ended_at
		FROM match_king_reigns WHERE tenant_id=? AND pool_id=?
		ORDER BY start_draw DESC, id DESC LIMIT ? OFFSET ?`,
		tenant, in.PoolId, limit, offset).Scan(&rows).Error; err != nil {
		return nil, err
	}

	var state kingStateRow
	stateRes := s.db.WithContext(ctx).Raw(`SELECT draw_seq FROM match_king_states
		WHERE tenant_id=? AND pool_id=? LIMIT 1`,
		tenant, in.PoolId).Scan(&state)
	if stateRes.Error != nil {
		return nil, stateRes.Error
	}

	out := &matchpb.ListKingHistoryResponse{
		Reigns: make([]*matchpb.KingReign, 0, len(rows)),
		Total:  total,
	}
	for i := range rows {
		row := &rows[i]
		item := &matchpb.KingReign{
			UserId: row.UserID, SessionId: row.SessionID,
			StartDraw: row.StartDraw, EndDraw: row.EndDraw, DrawCount: row.DrawCount,
			RewardCentiPoints: row.RewardCentiPoints, CreditedPoints: row.CreditedPoints,
			StartedAt: row.StartedAt.Unix(), Active: row.Status == matchKingReignActive,
		}
		if row.EndedAt != nil {
			item.EndedAt = row.EndedAt.Unix()
		}
		if item.Active {
			item.DrawCount = state.DrawSeq - row.StartDraw
			if item.DrawCount < 0 {
				item.DrawCount = 0
			}
			rewardPerDraw := row.RewardPerDrawCenti
			if rewardPerDraw <= 0 {
				rewardPerDraw = matchKingDefaultRewardCenti
			}
			if rewardPerDraw > 0 && item.DrawCount <= math.MaxInt64/rewardPerDraw {
				item.RewardCentiPoints = item.DrawCount * rewardPerDraw
			}
			item.EndDraw = 0
			item.EndedAt = 0
		}
		out.Reigns = append(out.Reigns, item)
	}
	if len(rows) == limit {
		out.NextPageToken = fmt.Sprintf("%d", offset+limit)
	}
	return out, nil
}
