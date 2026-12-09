package match

import (
	"fmt"
	"math"
	"sync"
	"testing"
	"time"

	matchpb "lucky/apps/gacha/match"

	"gorm.io/gorm"
)

func createKingTestPool(t *testing.T, s *Server, config string) int64 {
	t.Helper()
	resp, err := s.CreatePool(matchCtx(), &matchpb.CreatePoolRequest{
		Name:              fmt.Sprintf("match-king-concurrency-%d", time.Now().UnixNano()),
		PriceFen:          1000,
		RoundsPerPurchase: 1,
		MaxPairCount:      14,
		ConfigJson:        config,
		Prizes: []*matchpb.Prize{
			{PrizeIndex: 1, TotalPairCount: 0, Quantity: 1000, Remaining: 1000, Name: "参与奖", Grade: "N", PrizeKind: matchpb.PrizeKind_PRIZE_KIND_CASH, CashFen: 10},
			{PrizeIndex: 2, TotalPairCount: 14, Quantity: 1000, Remaining: 1000, Name: "吉王赏", Grade: "S", PrizeKind: matchpb.PrizeKind_PRIZE_KIND_CASH, CashFen: 100},
		},
	})
	if err != nil {
		t.Fatalf("create king pool: %v", err)
	}
	poolID := resp.Pool.Id
	t.Cleanup(func() { cleanupMatchPool(t, s, poolID) })
	return poolID
}

func runConcurrentKingDraws(t *testing.T, s *Server, poolID int64, config string, ids []int64, users []int64, tiers []int32) {
	t.Helper()
	start := make(chan struct{})
	errCh := make(chan error, len(ids))
	var wg sync.WaitGroup
	for i := range ids {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			<-start
			err := s.db.Transaction(func(tx *gorm.DB) error {
				return s.applyKing(matchCtx(), tx, 1, &sessionRow{
					ID: ids[i], PoolID: poolID, PoolVersion: 1,
					UserID: users[i], RulesJSON: config,
				}, tiers[i])
			})
			errCh <- err
		}(i)
	}
	close(start)
	wg.Wait()
	close(errCh)
	for err := range errCh {
		if err != nil {
			t.Fatalf("concurrent king draw: %v", err)
		}
	}
}

func TestMatchKingRewardCannotExceedPrice(t *testing.T) {
	s := testMatchServer(t)
	config := `{"kingPrizeTotalPairCount":14,"kingRewardCentiPoints":139}`
	prizes := []*matchpb.Prize{
		{PrizeIndex: 1, TotalPairCount: 0, Quantity: 10, Remaining: 10, Name: "参与奖", Grade: "N", PrizeKind: matchpb.PrizeKind_PRIZE_KIND_CASH, CashFen: 10},
		{PrizeIndex: 2, TotalPairCount: 14, Quantity: 10, Remaining: 10, Name: "吉王赏", Grade: "S", PrizeKind: matchpb.PrizeKind_PRIZE_KIND_CASH, CashFen: 100},
	}
	_, err := s.CreatePool(matchCtx(), &matchpb.CreatePoolRequest{
		Name: fmt.Sprintf("match-king-loss-%d", time.Now().UnixNano()), PriceFen: 100,
		RoundsPerPurchase: 1, MaxPairCount: 14, ConfigJson: config, Prizes: prizes,
	})
	if err == nil {
		t.Fatal("expected low-price pool with king reward above price to be rejected")
	}
	valid, err := s.CreatePool(matchCtx(), &matchpb.CreatePoolRequest{
		Name: fmt.Sprintf("match-king-safe-%d", time.Now().UnixNano()), PriceFen: 1000,
		RoundsPerPurchase: 1, MaxPairCount: 14, ConfigJson: config, Prizes: prizes,
	})
	if err != nil {
		t.Fatalf("expected safe pool to be created: %v", err)
	}
	t.Cleanup(func() { cleanupMatchPool(t, s, valid.Pool.Id) })
}

func TestMatchKingConcurrentDrawSequence(t *testing.T) {
	s := testMatchServer(t)
	config := `{"kingPrizeTotalPairCount":14,"kingRewardCentiPoints":139}`
	poolID := createKingTestPool(t, s, config)

	const n = 40
	base := time.Now().UnixNano()
	ids := make([]int64, n)
	users := make([]int64, n)
	tiers := make([]int32, n)
	for i := 0; i < n; i++ {
		ids[i] = base + int64(i)
		users[i] = int64(1000 + i)
		tiers[i] = 0
	}
	t.Cleanup(func() {
		for _, id := range ids {
			_ = s.db.Exec(`DELETE FROM match_outbox_events WHERE tenant_id=1 AND aggregate_id=?`, fmt.Sprintf("%d", id)).Error
		}
	})
	runConcurrentKingDraws(t, s, poolID, config, ids, users, tiers)

	var state kingStateRow
	if err := s.db.Raw(`SELECT draw_seq, king_user_id, king_start_draw FROM match_king_states
		WHERE tenant_id=1 AND pool_id=?`, poolID).Scan(&state).Error; err != nil {
		t.Fatalf("load state: %v", err)
	}
	if state.DrawSeq != n || state.KingUserID != 0 {
		t.Fatalf("unexpected state after %d concurrent draws: %+v", n, state)
	}

	winnerID := base + int64(n)
	winnerUser := int64(9999)
	t.Cleanup(func() {
		_ = s.db.Exec(`DELETE FROM match_outbox_events WHERE tenant_id=1 AND aggregate_id=?`, fmt.Sprintf("%d", winnerID)).Error
	})
	if err := s.applyKing(matchCtx(), s.db, 1, &sessionRow{
		ID: winnerID, PoolID: poolID, PoolVersion: 1, UserID: winnerUser, RulesJSON: config,
	}, 14); err != nil {
		t.Fatalf("apply winner: %v", err)
	}
	if err := s.db.Raw(`SELECT draw_seq, king_user_id, king_start_draw FROM match_king_states
		WHERE tenant_id=1 AND pool_id=?`, poolID).Scan(&state).Error; err != nil {
		t.Fatalf("reload state: %v", err)
	}
	if state.DrawSeq != n+1 || state.KingUserID != winnerUser || state.KingStartDraw != n+1 {
		t.Fatalf("unexpected state after winner: %+v", state)
	}
	var reignCount int64
	if err := s.db.Raw(`SELECT COUNT(*) FROM match_king_reigns WHERE tenant_id=1 AND pool_id=?`, poolID).Scan(&reignCount).Error; err != nil {
		t.Fatalf("count reigns: %v", err)
	}
	if reignCount != 1 {
		t.Fatalf("expected 1 reign, got %d", reignCount)
	}
}

func TestMatchKingConcurrentTakeovers(t *testing.T) {
	s := testMatchServer(t)
	config := `{"kingPrizeTotalPairCount":14,"kingRewardCentiPoints":139}`
	poolID := createKingTestPool(t, s, config)

	const n = 25
	base := time.Now().UnixNano()
	ids := make([]int64, n)
	users := make([]int64, n)
	tiers := make([]int32, n)
	winners := 0
	for i := 0; i < n; i++ {
		ids[i] = base + int64(i)
		users[i] = int64(2000 + i)
		if i%5 == 4 {
			tiers[i] = 14
			winners++
		}
	}
	t.Cleanup(func() {
		for _, id := range ids {
			_ = s.db.Exec(`DELETE FROM match_outbox_events WHERE tenant_id=1 AND aggregate_id=?`, fmt.Sprintf("%d", id)).Error
		}
		for _, user := range users {
			_ = s.db.Exec(`DELETE FROM match_king_reward_carry WHERE tenant_id=1 AND user_id=?`, user).Error
		}
	})
	runConcurrentKingDraws(t, s, poolID, config, ids, users, tiers)

	var state kingStateRow
	if err := s.db.Raw(`SELECT draw_seq, king_user_id, king_start_draw FROM match_king_states
		WHERE tenant_id=1 AND pool_id=?`, poolID).Scan(&state).Error; err != nil {
		t.Fatalf("load state: %v", err)
	}
	if state.DrawSeq != n || state.KingUserID == 0 {
		t.Fatalf("unexpected final state: %+v", state)
	}

	var reigns []kingReignRow
	if err := s.db.Raw(`SELECT id, user_id, session_id, start_draw, end_draw, draw_count,
		reward_per_draw_centi, reward_centi_points, credited_points, status, reward_status,
		started_at, ended_at
		FROM match_king_reigns WHERE tenant_id=1 AND pool_id=? ORDER BY start_draw`, poolID).Scan(&reigns).Error; err != nil {
		t.Fatalf("load reigns: %v", err)
	}
	if len(reigns) != winners {
		t.Fatalf("expected %d reigns, got %d", winners, len(reigns))
	}
	active := 0
	minStart := int64(math.MaxInt64)
	settledDraws := int64(0)
	for i := range reigns {
		r := &reigns[i]
		if r.StartDraw < minStart {
			minStart = r.StartDraw
		}
		if r.Status == matchKingReignActive {
			active++
			continue
		}
		if r.DrawCount <= 0 {
			t.Fatalf("settled reign %d has non-positive draw count %d", r.ID, r.DrawCount)
		}
		settledDraws += r.DrawCount
		var next int64
		if err := s.db.Raw(`SELECT COUNT(*) FROM match_king_reigns
			WHERE tenant_id=1 AND pool_id=? AND start_draw=?`, poolID, r.EndDraw).Scan(&next).Error; err != nil {
			t.Fatalf("check next reign: %v", err)
		}
		if next == 0 {
			t.Fatalf("settled reign %d end_draw=%d does not match any new king draw", r.ID, r.EndDraw)
		}
	}
	if active != 1 {
		t.Fatalf("expected exactly 1 active reign, got %d", active)
	}
	activeDraws := state.DrawSeq - state.KingStartDraw
	if activeDraws < 0 {
		t.Fatalf("negative active draw count %d", activeDraws)
	}
	if got, want := settledDraws+activeDraws, state.DrawSeq-minStart; got != want {
		t.Fatalf("king-covered draws mismatch: got %d want %d", got, want)
	}
	var duplicateSessions int64
	if err := s.db.Raw(`SELECT COUNT(*) FROM (
		SELECT session_id FROM match_king_reigns WHERE tenant_id=1 AND pool_id=?
		GROUP BY session_id HAVING COUNT(*) > 1
	) x`, poolID).Scan(&duplicateSessions).Error; err != nil {
		t.Fatalf("check duplicate sessions: %v", err)
	}
	if duplicateSessions != 0 {
		t.Fatalf("found %d duplicate reign sessions", duplicateSessions)
	}
}

func TestMatchKingSameUserAcrossPoolsConcurrent(t *testing.T) {
	s := testMatchServer(t)
	config := `{"kingPrizeTotalPairCount":14,"kingRewardCentiPoints":139}`
	poolA := createKingTestPool(t, s, config)
	poolB := createKingTestPool(t, s, config)
	base := time.Now().UnixNano()
	ids := []int64{base, base + 1, base + 2, base + 3}
	t.Cleanup(func() {
		for _, id := range ids {
			_ = s.db.Exec(`DELETE FROM match_outbox_events WHERE tenant_id=1 AND aggregate_id=?`, fmt.Sprintf("%d", id)).Error
		}
		_ = s.db.Exec(`DELETE FROM match_king_reward_carry WHERE tenant_id=1 AND user_id IN (6001,6002)`).Error
	})
	apply := func(poolID, id, user int64, tier int32) error {
		return s.db.Transaction(func(tx *gorm.DB) error {
			return s.applyKing(matchCtx(), tx, 1, &sessionRow{
				ID: id, PoolID: poolID, PoolVersion: 1, UserID: user, RulesJSON: config,
			}, tier)
		})
	}
	if err := apply(poolA, ids[0], 6001, 14); err != nil {
		t.Fatalf("pool A first king: %v", err)
	}
	if err := apply(poolB, ids[1], 6001, 14); err != nil {
		t.Fatalf("pool B first king: %v", err)
	}
	start := make(chan struct{})
	errCh := make(chan error, 2)
	var wg sync.WaitGroup
	for i, poolID := range []int64{poolA, poolB} {
		wg.Add(1)
		go func(i int, poolID int64) {
			defer wg.Done()
			<-start
			errCh <- apply(poolID, ids[2+i], 6002, 14)
		}(i, poolID)
	}
	close(start)
	wg.Wait()
	close(errCh)
	for err := range errCh {
		if err != nil {
			t.Fatalf("concurrent takeover: %v", err)
		}
	}
	var sums struct {
		TotalDraws    int64 `gorm:"column:total_draws"`
		TotalReward   int64 `gorm:"column:total_reward"`
		TotalCredited int64 `gorm:"column:total_credited"`
		SettledCount  int64 `gorm:"column:settled_count"`
	}
	if err := s.db.Raw(`SELECT COALESCE(SUM(draw_count),0) AS total_draws,
		COALESCE(SUM(reward_centi_points),0) AS total_reward,
		COALESCE(SUM(credited_points),0) AS total_credited,
		COUNT(*) AS settled_count
		FROM match_king_reigns
		WHERE tenant_id=1 AND pool_id IN (?,?) AND user_id=6001 AND status=1`,
		poolA, poolB).Scan(&sums).Error; err != nil {
		t.Fatalf("sum reigns: %v", err)
	}
	if sums.TotalDraws != 2 || sums.TotalReward != 278 || sums.TotalCredited != 3 || sums.SettledCount != 2 {
		t.Fatalf("unexpected cross-pool sums: %+v", sums)
	}
	var carry int64
	if err := s.db.Raw(`SELECT remainder_centi FROM match_king_reward_carry
		WHERE tenant_id=1 AND user_id=6001`).Scan(&carry).Error; err != nil {
		t.Fatalf("load carry: %v", err)
	}
	if carry != -22 {
		t.Fatalf("unexpected carry: %d", carry)
	}
}

func TestMatchKingSettleConcurrentSessions(t *testing.T) {
	s := testMatchServer(t)
	config := `{"kingPrizeTotalPairCount":14,"kingRewardCentiPoints":139}`
	poolID := createKingTestPool(t, s, config)
	published, err := s.PublishPool(matchCtx(), &matchpb.PoolKeyRequest{PoolId: poolID})
	if err != nil {
		t.Fatalf("publish pool: %v", err)
	}
	_ = published

	const n = 20
	type target struct {
		sessionID int64
		pairs     int32
	}
	targets := make([]target, 0, n)
	winners := 0
	for i := 0; i < n; i++ {
		requestID := fmt.Sprintf("match-king-settle-concurrent-%d-%d", time.Now().UnixNano(), i)
		started, err := s.StartSession(matchCtx(), &matchpb.StartSessionRequest{
			RequestId: requestID, UserId: int64(7000 + i), PoolId: poolID,
		})
		if err != nil {
			t.Fatalf("start session %d: %v", i, err)
		}
		pairs := int32(0)
		if i%2 == 0 {
			pairs = 14
			winners++
		}
		targets = append(targets, target{sessionID: started.Session.Id, pairs: pairs})
	}

	start := make(chan struct{})
	errCh := make(chan error, n)
	var wg sync.WaitGroup
	for _, item := range targets {
		wg.Add(1)
		go func(item target) {
			defer wg.Done()
			<-start
			errCh <- s.db.Transaction(func(tx *gorm.DB) error {
				sess, err := s.loadSessionForUpdate(matchCtx(), tx, 1, item.sessionID)
				if err != nil {
					return err
				}
				sess.TotalPairCount = item.pairs
				return s.settle(matchCtx(), tx, 1, sess)
			})
		}(item)
	}
	close(start)
	wg.Wait()
	close(errCh)
	for err := range errCh {
		if err != nil {
			t.Fatalf("concurrent settle: %v", err)
		}
	}

	var state kingStateRow
	if err := s.db.Raw(`SELECT draw_seq, king_user_id FROM match_king_states
		WHERE tenant_id=1 AND pool_id=?`, poolID).Scan(&state).Error; err != nil {
		t.Fatalf("load state: %v", err)
	}
	if state.DrawSeq != n || state.KingUserID == 0 {
		t.Fatalf("unexpected state after concurrent settles: %+v", state)
	}
	var reignCount, settlementCount, recordCount int64
	if err := s.db.Raw(`SELECT COUNT(*) FROM match_king_reigns WHERE tenant_id=1 AND pool_id=?`, poolID).Scan(&reignCount).Error; err != nil {
		t.Fatalf("count reigns: %v", err)
	}
	if reignCount != int64(winners) {
		t.Fatalf("expected %d reigns, got %d", winners, reignCount)
	}
	if err := s.db.Raw(`SELECT COUNT(*) FROM match_settlements WHERE tenant_id=1 AND session_id IN
		(SELECT id FROM match_sessions WHERE tenant_id=1 AND pool_id=?)`, poolID).Scan(&settlementCount).Error; err != nil {
		t.Fatalf("count settlements: %v", err)
	}
	if settlementCount != n {
		t.Fatalf("expected %d settlements, got %d", n, settlementCount)
	}
	if err := s.db.Raw(`SELECT COUNT(*) FROM match_records WHERE tenant_id=1 AND pool_id=? AND status=?`,
		poolID, MatchRecordCompleted).Scan(&recordCount).Error; err != nil {
		t.Fatalf("count records: %v", err)
	}
	if recordCount != n {
		t.Fatalf("expected %d completed records, got %d", n, recordCount)
	}
}

func TestMatchKingAcrossPoolVersions(t *testing.T) {
	s := testMatchServer(t)
	config := `{"kingPrizeTotalPairCount":14,"kingRewardCentiPoints":139}`
	poolID := createKingTestPool(t, s, config)
	base := time.Now().UnixNano()
	ids := []int64{base, base + 1, base + 2}
	t.Cleanup(func() {
		for _, id := range ids {
			_ = s.db.Exec(`DELETE FROM match_outbox_events WHERE tenant_id=1 AND aggregate_id=?`, fmt.Sprintf("%d", id)).Error
		}
	})
	apply := func(id, user int64, version int32, tier int32) {
		t.Helper()
		if err := s.applyKing(matchCtx(), s.db, 1, &sessionRow{
			ID: id, PoolID: poolID, PoolVersion: version, UserID: user, RulesJSON: config,
		}, tier); err != nil {
			t.Fatalf("apply king version %d: %v", version, err)
		}
	}
	apply(ids[0], 3001, 1, 14)
	apply(ids[1], 3002, 2, 0)
	apply(ids[2], 3003, 2, 14)

	var state kingStateRow
	if err := s.db.Raw(`SELECT pool_version, draw_seq, king_user_id, king_start_draw FROM match_king_states
		WHERE tenant_id=1 AND pool_id=?`, poolID).Scan(&state).Error; err != nil {
		t.Fatalf("load state: %v", err)
	}
	if state.DrawSeq != 3 || state.KingUserID != 3003 || state.KingStartDraw != 3 || state.PoolVersion != 2 {
		t.Fatalf("unexpected state across versions: %+v", state)
	}
	var settled struct {
		DrawCount         int64
		RewardCentiPoints int64
	}
	if err := s.db.Raw(`SELECT draw_count, reward_centi_points FROM match_king_reigns
		WHERE tenant_id=1 AND session_id=?`, ids[0]).Scan(&settled).Error; err != nil {
		t.Fatalf("load settled reign: %v", err)
	}
	if settled.DrawCount != 2 || settled.RewardCentiPoints != 278 {
		t.Fatalf("unexpected cross-version reign: %+v", settled)
	}
}

func TestMatchKingCarryBounds(t *testing.T) {
	s := testMatchServer(t)
	const userID = int64(4001)
	t.Cleanup(func() {
		_ = s.db.Exec(`DELETE FROM match_king_reward_carry WHERE tenant_id=1 AND user_id=?`, userID).Error
		_ = s.db.Exec(`DELETE FROM match_outbox_events WHERE tenant_id=1 AND aggregate_id LIKE ?`, "carry-test-%").Error
	})
	var exact, credited int64
	amounts := []int64{139, 139, 278, 1, 99, 100, 0, 51, 49, 139, 139, 139, 139, 139}
	err := s.db.Transaction(func(tx *gorm.DB) error {
		for _, amount := range amounts {
			credit, remainder, err := creditKingReward(tx, 1, userID, amount)
			if err != nil {
				return err
			}
			exact += amount
			credited += credit
			if remainder < -50 || remainder > 49 {
				t.Fatalf("carry remainder out of bounds: %d", remainder)
			}
			if got := exact - credited*100; got != remainder {
				t.Fatalf("carry invariant broken: exact=%d credited=%d remainder=%d", exact, credited, remainder)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatalf("carry test: %v", err)
	}
}

func TestMatchKingOverflowRollsBack(t *testing.T) {
	s := testMatchServer(t)
	config := `{"kingPrizeTotalPairCount":14,"kingRewardCentiPoints":139}`
	poolID := createKingTestPool(t, s, config)
	base := time.Now().UnixNano()
	firstID := base
	winID := base + 1
	t.Cleanup(func() {
		_ = s.db.Exec(`DELETE FROM match_outbox_events WHERE tenant_id=1 AND aggregate_id IN (?,?)`,
			fmt.Sprintf("%d", firstID), fmt.Sprintf("%d", winID)).Error
	})
	if err := s.applyKing(matchCtx(), s.db, 1, &sessionRow{
		ID: firstID, PoolID: poolID, PoolVersion: 1, UserID: 5001, RulesJSON: config,
	}, 14); err != nil {
		t.Fatalf("first king: %v", err)
	}
	if err := s.db.Exec(`UPDATE match_king_reigns SET reward_per_draw_centi=?
		WHERE tenant_id=1 AND pool_id=? AND status=0`, int64(math.MaxInt64/2+1), poolID).Error; err != nil {
		t.Fatalf("inflate reward: %v", err)
	}
	if err := s.db.Exec(`UPDATE match_king_states SET draw_seq=2, king_start_draw=1
		WHERE tenant_id=1 AND pool_id=?`, poolID).Error; err != nil {
		t.Fatalf("advance draw seq: %v", err)
	}
	before := kingStateRow{}
	if err := s.db.Raw(`SELECT draw_seq, king_user_id, king_start_draw FROM match_king_states
		WHERE tenant_id=1 AND pool_id=?`, poolID).Scan(&before).Error; err != nil {
		t.Fatalf("load before: %v", err)
	}
	err := s.db.Transaction(func(tx *gorm.DB) error {
		return s.applyKing(matchCtx(), tx, 1, &sessionRow{
			ID: winID, PoolID: poolID, PoolVersion: 1, UserID: 5002, RulesJSON: config,
		}, 14)
	})
	if err == nil {
		t.Fatal("expected overflow error")
	}
	after := kingStateRow{}
	if err := s.db.Raw(`SELECT draw_seq, king_user_id, king_start_draw FROM match_king_states
		WHERE tenant_id=1 AND pool_id=?`, poolID).Scan(&after).Error; err != nil {
		t.Fatalf("load after: %v", err)
	}
	if after.DrawSeq != before.DrawSeq || after.KingUserID != before.KingUserID {
		t.Fatalf("overflow did not roll back: before=%+v after=%+v", before, after)
	}
}
