package match

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	matchpb "lucky/apps/gacha/match"
	"lucky/pkg/utils/dbx"
	"lucky/pkg/utils/tenantctx"

	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func testMatchServer(t *testing.T) *Server {
	t.Helper()
	dsn := os.Getenv("LUCKY_TEST_MYSQL_DSN")
	if dsn == "" {
		t.Skip("LUCKY_TEST_MYSQL_DSN not set")
	}
	db, err := dbx.Open(dbx.Config{
		DataSource:             dsn,
		MaxOpenConns:           20,
		MaxIdleConns:           10,
		ConnMaxLifetimeSeconds: 300,
	})
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	db.Logger = logger.Default.LogMode(logger.Silent)
	return NewServer(db)
}

func matchCtx() context.Context {
	return tenantctx.WithTenant(context.Background(), 1)
}

func createMatchPool(t *testing.T, s *Server) int64 {
	t.Helper()
	resp, err := s.CreatePool(matchCtx(), &matchpb.CreatePoolRequest{
		Name:              fmt.Sprintf("match-test-%d", time.Now().UnixNano()),
		PriceFen:          1000,
		RoundsPerPurchase: 1,
		MaxPairCount:      1,
		ConfigJson:        `{"secondDestinyEnabled":false}`,
		Prizes: []*matchpb.Prize{
			{PrizeIndex: 1, TotalPairCount: 0, Quantity: 10, Remaining: 10, Name: "参与奖", Grade: "N", PrizeKind: matchpb.PrizeKind_PRIZE_KIND_CASH, CashFen: 10},
			{PrizeIndex: 2, TotalPairCount: 1, Quantity: 10, Remaining: 10, Name: "配对奖", Grade: "A", PrizeKind: matchpb.PrizeKind_PRIZE_KIND_CASH, CashFen: 100},
		},
	})
	if err != nil {
		t.Fatalf("create pool: %v", err)
	}
	published, err := s.PublishPool(matchCtx(), &matchpb.PoolKeyRequest{PoolId: resp.Pool.Id})
	if err != nil {
		t.Fatalf("publish pool: %v", err)
	}
	t.Cleanup(func() { cleanupMatchPool(t, s, published.Pool.Id) })
	return published.Pool.Id
}

func cleanupMatchPool(t *testing.T, s *Server, poolID int64) {
	t.Helper()
	ctx := context.Background()
	_ = s.db.WithContext(ctx).Exec(`DELETE FROM match_outbox_events WHERE tenant_id=1 AND (
		aggregate_id IN (SELECT request_id FROM match_sessions WHERE tenant_id=1 AND pool_id=?) OR
		aggregate_id IN (SELECT CAST(id AS CHAR) COLLATE utf8mb4_0900_ai_ci FROM match_sessions WHERE tenant_id=1 AND pool_id=?))`,
		poolID, poolID).Error
	_ = s.db.WithContext(ctx).Exec(`DELETE ka FROM kernel_aggregates ka
		JOIN kernel_effects ke ON ke.tenant_id=ka.tenant_id AND ke.aggregate_id=ka.id
		WHERE ke.tenant_id=1 AND ke.effect_type IN ('outbox.publish', 'outbox.info')
		  AND JSON_UNQUOTE(JSON_EXTRACT(ke.payload, '$.aggregateId')) IN (
		      SELECT request_id FROM match_sessions WHERE tenant_id=1 AND pool_id=?
		      UNION SELECT CAST(id AS CHAR) FROM match_sessions WHERE tenant_id=1 AND pool_id=?
		  )`, poolID, poolID).Error
	_ = s.db.WithContext(ctx).Exec(`DELETE FROM kernel_effects
		WHERE tenant_id=1 AND effect_type IN ('outbox.publish', 'outbox.info')
		  AND JSON_UNQUOTE(JSON_EXTRACT(payload, '$.aggregateId')) IN (
		      SELECT request_id FROM match_sessions WHERE tenant_id=1 AND pool_id=?
		      UNION SELECT CAST(id AS CHAR) FROM match_sessions WHERE tenant_id=1 AND pool_id=?
		  )`, poolID, poolID).Error
	for _, q := range []string{
		"DELETE FROM match_awards WHERE tenant_id=1 AND pool_id=?",
		"DELETE FROM match_settlements WHERE tenant_id=1 AND session_id IN (SELECT id FROM match_sessions WHERE tenant_id=1 AND pool_id=?)",
		"DELETE FROM match_rounds WHERE tenant_id=1 AND session_id IN (SELECT id FROM match_sessions WHERE tenant_id=1 AND pool_id=?)",
		"DELETE FROM match_records WHERE tenant_id=1 AND pool_id=?",
		"DELETE FROM game_session_transitions WHERE tenant_id=1 AND mode='match' AND request_id IN (SELECT request_id FROM match_sessions WHERE tenant_id=1 AND pool_id=?)",
		"DELETE FROM game_sessions WHERE tenant_id=1 AND mode='match' AND request_id IN (SELECT request_id FROM match_sessions WHERE tenant_id=1 AND pool_id=?)",
		"DELETE FROM match_king_reigns WHERE tenant_id=1 AND pool_id=?",
		"DELETE FROM match_king_states WHERE tenant_id=1 AND pool_id=?",
		"DELETE FROM match_king_reward_carry WHERE tenant_id=1 AND user_id IN (SELECT user_id FROM match_sessions WHERE tenant_id=1 AND pool_id=?)",
		"DELETE FROM match_sessions WHERE tenant_id=1 AND pool_id=?",
		"DELETE FROM match_prizes WHERE tenant_id=1 AND pool_id=?",
		"DELETE FROM match_pools WHERE tenant_id=1 AND id=?",
	} {
		_ = s.db.WithContext(ctx).Exec(q, poolID).Error
	}
}

func TestMatchRoundSettlement(t *testing.T) {
	s := testMatchServer(t)
	poolID := createMatchPool(t, s)
	requestID := fmt.Sprintf("match-test-%d", time.Now().UnixNano())

	started, err := s.StartSession(matchCtx(), &matchpb.StartSessionRequest{
		RequestId: requestID, UserId: 1, PoolId: poolID,
	})
	if err != nil {
		t.Fatalf("start session: %v", err)
	}
	sessionID := started.Session.Id
	if _, err := s.SelectDestiny(matchCtx(), &matchpb.SelectDestinyRequest{
		SessionId: sessionID, RoundNo: 1, PatternId: 1,
	}); err != nil {
		t.Fatalf("select destiny: %v", err)
	}
	roundResp, err := s.GetRound(matchCtx(), &matchpb.GetRoundRequest{SessionId: sessionID, RoundNo: 1})
	if err != nil {
		t.Fatalf("get round: %v", err)
	}
	round := roundResp.Round
	if len(round.Hand) != 9 {
		t.Fatalf("expected hand 9, got %d", len(round.Hand))
	}

	// Make at most a few actions until the round is terminal.
	for i := 0; i < 4 && !round.Completed; i++ {
		cardA, cardB := findPair(round.Hand)
		if cardA > 0 {
			resp, err := s.ApplyPair(matchCtx(), &matchpb.ApplyPairRequest{
				SessionId: sessionID, RoundNo: 1, CardA: cardA, CardB: cardB,
			})
			if err != nil {
				t.Fatalf("apply pair: %v", err)
			}
			round = resp.Round
			break
		}
		if round.AvailableDestiny > 0 {
			resp, err := s.ApplyDestinyDraw(matchCtx(), &matchpb.ApplyDestinyDrawRequest{
				SessionId: sessionID, RoundNo: 1,
			})
			if err != nil {
				t.Fatalf("destiny draw: %v", err)
			}
			round = resp.Round
			continue
		}
		break
	}

	completed, err := s.CompleteRound(matchCtx(), &matchpb.CompleteRoundRequest{SessionId: sessionID, RoundNo: 1})
	if err != nil {
		t.Fatalf("complete round: %v", err)
	}
	if completed.Session.State != matchpb.SessionState_SESSION_STATE_COMPLETED {
		t.Fatalf("expected completed, got %v", completed.Session.State)
	}
	if len(completed.Session.Awards) != 1 {
		t.Fatalf("expected 1 award, got %d", len(completed.Session.Awards))
	}
	if completed.Session.TotalPairCount < 0 || completed.Session.TotalPairCount > 1 {
		t.Fatalf("unexpected total pairs %d", completed.Session.TotalPairCount)
	}

	var settlementStatus int
	if err := s.db.WithContext(context.Background()).
		Table("match_settlements").
		Select("status").
		Where("tenant_id=1 AND session_id=?", sessionID).
		Row().Scan(&settlementStatus); err != nil {
		t.Fatalf("scan settlement status: %v", err)
	}
	if settlementStatus != 0 {
		t.Fatalf("expected settlement status CREATED before worker grant, got %d", settlementStatus)
	}
	var remaining int32
	if err := s.db.WithContext(context.Background()).
		Raw(`SELECT remaining FROM match_prizes WHERE tenant_id=1 AND pool_id=? AND total_pair_count=?`,
			completed.Session.PoolId, completed.Session.TotalPairCount).Scan(&remaining).Error; err != nil {
		t.Fatalf("scan prize remaining: %v", err)
	}
	if remaining != 9 {
		t.Fatalf("expected prize remaining 9 after settlement, got %d", remaining)
	}

	var projection struct {
		State   int32
		Version int64
	}
	if err := s.db.Raw(`SELECT state, version FROM gacha_play.game_sessions
		WHERE tenant_id=1 AND mode='match' AND request_id=?`, requestID).Scan(&projection).Error; err != nil {
		t.Fatalf("load match session projection: %v", err)
	}
	if projection.State != MatchSessionCompleted {
		t.Fatalf("unexpected match session projection: %+v", projection)
	}
	var toStates []int32
	if err := s.db.Raw(`SELECT to_state FROM gacha_play.game_session_transitions
		WHERE tenant_id=1 AND mode='match' AND request_id=? ORDER BY id`, requestID).Scan(&toStates).Error; err != nil {
		t.Fatalf("load match transitions: %v", err)
	}
	hasSettling, hasCompleted := false, false
	for _, state := range toStates {
		hasSettling = hasSettling || state == MatchSessionSettling
		hasCompleted = hasCompleted || state == MatchSessionCompleted
	}
	if !hasSettling || !hasCompleted {
		t.Fatalf("expected SETTLING and COMPLETED transitions, got %v", toStates)
	}

	got, err := s.GetSessionByRequest(matchCtx(), &matchpb.GetSessionByRequestRequest{RequestId: requestID, UserId: 1})
	if err != nil {
		t.Fatalf("get session by request: %v", err)
	}
	if got.Session.Id != sessionID || len(got.Session.Awards) != 1 {
		t.Fatalf("unexpected session: %+v", got.Session)
	}
}

func TestMatchSkipLogsTransition(t *testing.T) {
	s := testMatchServer(t)
	poolID := createMatchPool(t, s)
	requestID := fmt.Sprintf("match-skip-%d", time.Now().UnixNano())

	started, err := s.StartSession(matchCtx(), &matchpb.StartSessionRequest{
		RequestId: requestID, UserId: 1, PoolId: poolID,
	})
	if err != nil {
		t.Fatalf("start session: %v", err)
	}
	sessionID := started.Session.Id
	if _, err := s.SelectDestiny(matchCtx(), &matchpb.SelectDestinyRequest{
		SessionId: sessionID, RoundNo: 1, PatternId: 1,
	}); err != nil {
		t.Fatalf("select destiny: %v", err)
	}
	if _, err := s.SkipMatch(matchCtx(), &matchpb.SkipMatchRequest{SessionId: sessionID, UserId: 1}); err != nil {
		t.Fatalf("skip session: %v", err)
	}

	var projection struct {
		State   int32
		Version int64
	}
	if err := s.db.Raw(`SELECT state, version FROM gacha_play.game_sessions
		WHERE tenant_id=1 AND mode='match' AND request_id=?`, requestID).Scan(&projection).Error; err != nil {
		t.Fatalf("load match projection: %v", err)
	}
	if projection.State != MatchSessionExpired {
		t.Fatalf("expected expired projection, got %+v", projection)
	}
	var transitions int64
	if err := s.db.Raw(`SELECT COUNT(*) FROM gacha_play.game_session_transitions
		WHERE tenant_id=1 AND mode='match' AND request_id=? AND to_state=?`,
		requestID, MatchSessionExpired).Scan(&transitions).Error; err != nil {
		t.Fatalf("count expire transitions: %v", err)
	}
	if transitions != 1 {
		t.Fatalf("expected 1 expire transition, got %d", transitions)
	}
	var recordStatus int32
	if err := s.db.Raw(`SELECT status FROM gacha_play.match_records
		WHERE tenant_id=1 AND request_id=?`, requestID).Scan(&recordStatus).Error; err != nil {
		t.Fatalf("load match record: %v", err)
	}
	if recordStatus != MatchRecordExpired {
		t.Fatalf("expected record EXPIRED, got %d", recordStatus)
	}
}

func TestMatchKingReward(t *testing.T) {
	s := testMatchServer(t)
	ctx := matchCtx()
	config := `{"secondDestinyEnabled":false,"kingPrizeTotalPairCount":14,"kingRewardCentiPoints":139}`
	resp, err := s.CreatePool(ctx, &matchpb.CreatePoolRequest{
		Name:              fmt.Sprintf("match-king-%d", time.Now().UnixNano()),
		PriceFen:          2790,
		RoundsPerPurchase: 1,
		MaxPairCount:      14,
		ConfigJson:        config,
		Prizes: []*matchpb.Prize{
			{PrizeIndex: 1, TotalPairCount: 0, Quantity: 10, Remaining: 10, Name: "参与奖", Grade: "N", PrizeKind: matchpb.PrizeKind_PRIZE_KIND_CASH, CashFen: 10},
			{PrizeIndex: 2, TotalPairCount: 14, Quantity: 10, Remaining: 10, Name: "吉王赏", Grade: "S", PrizeKind: matchpb.PrizeKind_PRIZE_KIND_CASH, CashFen: 100},
		},
	})
	if err != nil {
		t.Fatalf("create pool: %v", err)
	}
	poolID := resp.Pool.Id
	t.Cleanup(func() { cleanupMatchPool(t, s, poolID) })

	base := time.Now().UnixNano()
	ids := []int64{base, base + 1, base + 2, base + 3}
	t.Cleanup(func() {
		for _, id := range ids {
			_ = s.db.Exec(`DELETE FROM match_outbox_events WHERE tenant_id=1 AND aggregate_id=?`,
				fmt.Sprintf("%d", id)).Error
		}
	})
	apply := func(sessionID, userID int64, prizeTier int32) {
		t.Helper()
		if err := s.applyKing(ctx, s.db, 1, &sessionRow{
			ID: sessionID, PoolID: poolID, PoolVersion: 1, UserID: userID, RulesJSON: config,
		}, prizeTier); err != nil {
			t.Fatalf("apply king: %v", err)
		}
	}

	apply(ids[0], 11, 14) // 第 1 抽：用户 11 成为吉王
	apply(ids[1], 22, 0)  // 第 2 抽：普通奖
	apply(ids[2], 33, 14) // 第 3 抽：用户 33 成为新吉王，结算用户 11 的 2 抽

	var state struct {
		KingUserID    int64
		KingStartDraw int64
		DrawSeq       int64
	}
	if err := s.db.Raw(`SELECT king_user_id, king_start_draw, draw_seq FROM match_king_states
		WHERE tenant_id=1 AND pool_id=? AND pool_version=1`, poolID).Scan(&state).Error; err != nil {
		t.Fatalf("load king state: %v", err)
	}
	if state.KingUserID != 33 || state.KingStartDraw != 3 || state.DrawSeq != 3 {
		t.Fatalf("unexpected king state: %+v", state)
	}

	var settled struct {
		UserID            int64
		DrawCount         int64
		RewardCentiPoints int64
		CreditedPoints    int64
		Status            int32
		RewardStatus      int32
	}
	if err := s.db.Raw(`SELECT user_id, draw_count, reward_centi_points, credited_points, status, reward_status
		FROM match_king_reigns WHERE tenant_id=1 AND session_id=?`, ids[0]).Scan(&settled).Error; err != nil {
		t.Fatalf("load settled reign: %v", err)
	}
	if settled.UserID != 11 || settled.DrawCount != 2 || settled.RewardCentiPoints != 278 ||
		settled.Status != 1 || settled.RewardStatus != 0 {
		t.Fatalf("unexpected settled reign: %+v", settled)
	}

	var events int64
	if err := s.db.Raw(`SELECT COUNT(*) FROM kernel_effects
		WHERE tenant_id=1 AND effect_type='outbox.publish'
		  AND JSON_UNQUOTE(JSON_EXTRACT(payload, '$.eventType'))='match.king.reward'
		  AND JSON_UNQUOTE(JSON_EXTRACT(payload, '$.aggregateId'))=?`,
		fmt.Sprintf("%d", ids[0])).Scan(&events).Error; err != nil {
		t.Fatalf("count king reward events: %v", err)
	}
	if events != 1 {
		t.Fatalf("expected 1 king reward event, got %d", events)
	}

	king, err := s.GetKing(ctx, &matchpb.GetKingRequest{PoolId: poolID})
	if err != nil {
		t.Fatalf("get king: %v", err)
	}
	if !king.Exists || king.UserId != 33 || king.StartDraw != 3 || king.TotalDraws != 3 ||
		king.PendingDrawCount != 0 || king.RewardCentiPointsPerDraw != 139 {
		t.Fatalf("unexpected king response: %+v", king)
	}

	// 同一用户再次抽中吉王赏：先结算上一段任期，再开启新任期。
	apply(ids[3], 33, 14)
	var sameUserSettled struct {
		DrawCount         int64
		RewardCentiPoints int64
	}
	if err := s.db.Raw(`SELECT draw_count, reward_centi_points FROM match_king_reigns
		WHERE tenant_id=1 AND session_id=?`, ids[2]).Scan(&sameUserSettled).Error; err != nil {
		t.Fatalf("load same-user reign: %v", err)
	}
	if sameUserSettled.DrawCount != 1 || sameUserSettled.RewardCentiPoints != 139 {
		t.Fatalf("unexpected same-user reign: %+v", sameUserSettled)
	}
	history, err := s.ListKingHistory(ctx, &matchpb.ListKingHistoryRequest{PoolId: poolID})
	if err != nil {
		t.Fatalf("list king history: %v", err)
	}
	if history.Total != 3 || len(history.Reigns) != 3 || !history.Reigns[0].Active {
		t.Fatalf("unexpected king history: %+v", history)
	}
}

func TestMatchKingOnSettle(t *testing.T) {
	s := testMatchServer(t)
	ctx := matchCtx()
	config := `{"secondDestinyEnabled":false,"kingPrizeTotalPairCount":14,"kingRewardCentiPoints":139}`
	resp, err := s.CreatePool(ctx, &matchpb.CreatePoolRequest{
		Name:              fmt.Sprintf("match-king-settle-%d", time.Now().UnixNano()),
		PriceFen:          2790,
		RoundsPerPurchase: 1,
		MaxPairCount:      14,
		ConfigJson:        config,
		Prizes: []*matchpb.Prize{
			{PrizeIndex: 1, TotalPairCount: 0, Quantity: 10, Remaining: 10, Name: "参与奖", Grade: "N", PrizeKind: matchpb.PrizeKind_PRIZE_KIND_CASH, CashFen: 10},
			{PrizeIndex: 2, TotalPairCount: 14, Quantity: 10, Remaining: 10, Name: "吉王赏", Grade: "S", PrizeKind: matchpb.PrizeKind_PRIZE_KIND_CASH, CashFen: 100},
		},
	})
	if err != nil {
		t.Fatalf("create pool: %v", err)
	}
	published, err := s.PublishPool(ctx, &matchpb.PoolKeyRequest{PoolId: resp.Pool.Id})
	if err != nil {
		t.Fatalf("publish pool: %v", err)
	}
	poolID := published.Pool.Id
	t.Cleanup(func() { cleanupMatchPool(t, s, poolID) })

	awardKing := func(userID int64, requestID string) int64 {
		t.Helper()
		started, err := s.StartSession(ctx, &matchpb.StartSessionRequest{
			RequestId: requestID, UserId: userID, PoolId: poolID,
		})
		if err != nil {
			t.Fatalf("start session: %v", err)
		}
		sessionID := started.Session.Id
		err = s.db.WithContext(context.Background()).Transaction(func(tx *gorm.DB) error {
			sess, err := s.loadSessionForUpdate(ctx, tx, 1, sessionID)
			if err != nil {
				return err
			}
			sess.TotalPairCount = 14
			return s.settle(ctx, tx, 1, sess)
		})
		if err != nil {
			t.Fatalf("settle king session: %v", err)
		}
		return sessionID
	}

	requestA := fmt.Sprintf("match-king-settle-a-%d", time.Now().UnixNano())
	awardKing(501, requestA)
	king, err := s.GetKing(ctx, &matchpb.GetKingRequest{PoolId: poolID})
	if err != nil {
		t.Fatalf("get king after first settle: %v", err)
	}
	if !king.Exists || king.UserId != 501 || king.StartDraw != 1 || king.TotalDraws != 1 {
		t.Fatalf("unexpected first king: %+v", king)
	}

	requestB := fmt.Sprintf("match-king-settle-b-%d", time.Now().UnixNano())
	sessionB := awardKing(502, requestB)
	king, err = s.GetKing(ctx, &matchpb.GetKingRequest{PoolId: poolID})
	if err != nil {
		t.Fatalf("get king after second settle: %v", err)
	}
	if !king.Exists || king.UserId != 502 || king.StartDraw != 2 || king.TotalDraws != 2 {
		t.Fatalf("unexpected second king: %+v", king)
	}
	var settled struct {
		UserID            int64
		DrawCount         int64
		RewardCentiPoints int64
		CreditedPoints    int64
		Status            int32
	}
	if err := s.db.Raw(`SELECT user_id, draw_count, reward_centi_points, credited_points, status
		FROM match_king_reigns WHERE tenant_id=1 AND session_id=(SELECT id FROM match_sessions WHERE tenant_id=1 AND request_id=?)`,
		requestA).Scan(&settled).Error; err != nil {
		t.Fatalf("load first reign: %v", err)
	}
	if settled.UserID != 501 || settled.DrawCount != 1 || settled.RewardCentiPoints != 139 ||
		settled.CreditedPoints != 1 || settled.Status != 1 {
		t.Fatalf("unexpected first reign: %+v", settled)
	}
	_ = sessionB
}

func findPair(hand []*matchpb.Card) (int32, int32) {
	seen := make(map[int32]int32)
	for _, c := range hand {
		if first, ok := seen[c.PatternId]; ok {
			return first, c.CardId
		}
		seen[c.PatternId] = c.CardId
	}
	return 0, 0
}
