package match

import (
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	matchpb "lucky/apps/gacha/match"
)

func TestMatchConcurrentPrizeStock(t *testing.T) {
	s := testMatchServer(t)
	poolResp, err := s.CreatePool(matchCtx(), &matchpb.CreatePoolRequest{
		Name:              fmt.Sprintf("match-stock-%d", time.Now().UnixNano()),
		PriceFen:          1000,
		RoundsPerPurchase: 1,
		MaxPairCount:      1,
		ConfigJson:        `{"secondDestinyEnabled":false}`,
		Prizes: []*matchpb.Prize{
			{PrizeIndex: 1, TotalPairCount: 0, Quantity: 10, Remaining: 10, Name: "base",
				Grade: "N", PrizeKind: matchpb.PrizeKind_PRIZE_KIND_CASH, CashFen: 10},
			{PrizeIndex: 2, TotalPairCount: 1, Quantity: 1, Remaining: 1, Name: "last",
				Grade: "S", PrizeKind: matchpb.PrizeKind_PRIZE_KIND_CASH, CashFen: 100},
		},
	})
	if err != nil {
		t.Fatalf("create pool: %v", err)
	}
	poolID := poolResp.Pool.Id
	if _, err := s.PublishPool(matchCtx(), &matchpb.PoolKeyRequest{PoolId: poolID}); err != nil {
		t.Fatalf("publish pool: %v", err)
	}
	t.Cleanup(func() { cleanupMatchPool(t, s, poolID) })

	reqA := fmt.Sprintf("match-stock-a-%d", time.Now().UnixNano())
	reqB := fmt.Sprintf("match-stock-b-%d", time.Now().UnixNano())
	sessionA := makeTerminalMatchSession(t, s, poolID, 1, reqA)
	sessionB := makeTerminalMatchSession(t, s, poolID, 2, reqB)

	var wg sync.WaitGroup
	errs := make([]error, 2)
	for i, sessionID := range []int64{sessionA, sessionB} {
		wg.Add(1)
		go func(i int, sessionID int64) {
			defer wg.Done()
			_, errs[i] = s.CompleteRound(matchCtx(), &matchpb.CompleteRoundRequest{
				SessionId: sessionID, RoundNo: 1,
			})
		}(i, sessionID)
	}
	wg.Wait()
	success := 0
	for _, err := range errs {
		if err == nil {
			success++
		}
	}
	if success != 1 {
		t.Fatalf("expected exactly 1 settlement, got %d: %v", success, errs)
	}
	var remaining int32
	if err := s.db.Raw(`SELECT remaining FROM match_prizes
		WHERE tenant_id=1 AND pool_id=? AND prize_index=2`, poolID).Scan(&remaining).Error; err != nil {
		t.Fatalf("load prize: %v", err)
	}
	if remaining != 0 {
		t.Fatalf("expected prize stock 0, got %d", remaining)
	}
	var awards int64
	if err := s.db.Raw(`SELECT COUNT(*) FROM match_awards
		WHERE tenant_id=1 AND pool_id=? AND prize_index=2`, poolID).Scan(&awards).Error; err != nil {
		t.Fatalf("count awards: %v", err)
	}
	if awards != 1 {
		t.Fatalf("expected 1 prize award, got %d", awards)
	}
}

func makeTerminalMatchSession(t *testing.T, s *Server, poolID, userID int64, requestID string) int64 {
	t.Helper()
	started, err := s.StartSession(matchCtx(), &matchpb.StartSessionRequest{
		RequestId: requestID, UserId: userID, PoolId: poolID,
	})
	if err != nil {
		t.Fatalf("start session: %v", err)
	}
	sessionID := started.Session.Id
	if _, err := s.SelectDestiny(matchCtx(), &matchpb.SelectDestinyRequest{
		SessionId: sessionID, RoundNo: 1, PatternId: 1, BuffChoice: 1,
	}); err != nil {
		t.Fatalf("select destiny: %v", err)
	}
	roundResp, err := s.GetRound(matchCtx(), &matchpb.GetRoundRequest{SessionId: sessionID, RoundNo: 1})
	if err != nil {
		t.Fatalf("get round: %v", err)
	}
	round := roundResp.Round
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
	if !round.Completed {
		t.Fatalf("session %d round did not reach terminal state", sessionID)
	}
	return sessionID
}

func TestMatchConcurrentCompleteRound(t *testing.T) {
	s := testMatchServer(t)
	poolID := createMatchPool(t, s)
	requestID := fmt.Sprintf("match-complete-concurrent-%d", time.Now().UnixNano())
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
	if !round.Completed {
		t.Fatal("round did not reach terminal state")
	}

	const workers = 10
	var success int64
	errs := make([]error, workers)
	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			_, errs[i] = s.CompleteRound(matchCtx(), &matchpb.CompleteRoundRequest{
				SessionId: sessionID, RoundNo: 1,
			})
			if errs[i] == nil {
				atomic.AddInt64(&success, 1)
			}
		}(i)
	}
	wg.Wait()
	if success == 0 {
		t.Fatalf("no complete-round call succeeded: %v", errs)
	}

	var state int32
	if err := s.db.Raw(`SELECT state FROM game_sessions
		WHERE tenant_id=1 AND mode='match' AND request_id=?`, requestID).Scan(&state).Error; err != nil {
		t.Fatalf("load projection: %v", err)
	}
	if state != MatchSessionCompleted {
		t.Fatalf("expected session COMPLETED, got %d", state)
	}
	var settlements, awards int64
	if err := s.db.Raw(`SELECT COUNT(*) FROM match_settlements
		WHERE tenant_id=1 AND session_id=?`, sessionID).Scan(&settlements).Error; err != nil {
		t.Fatalf("count settlements: %v", err)
	}
	if err := s.db.Raw(`SELECT COUNT(*) FROM match_awards
		WHERE tenant_id=1 AND request_id=?`, requestID).Scan(&awards).Error; err != nil {
		t.Fatalf("count awards: %v", err)
	}
	if settlements != 1 || awards != 1 {
		t.Fatalf("expected 1 settlement and 1 award, got %d/%d", settlements, awards)
	}
}
