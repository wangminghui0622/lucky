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
		PriceFen:          100,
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
	_ = s.db.WithContext(ctx).Exec(`DELETE FROM match_outbox_events WHERE tenant_id=1 AND aggregate_id IN
		(SELECT request_id FROM match_sessions WHERE tenant_id=1 AND pool_id=?)`, poolID).Error
	for _, q := range []string{
		"DELETE FROM match_awards WHERE tenant_id=1 AND pool_id=?",
		"DELETE FROM match_settlements WHERE tenant_id=1 AND session_id IN (SELECT id FROM match_sessions WHERE tenant_id=1 AND pool_id=?)",
		"DELETE FROM match_rounds WHERE tenant_id=1 AND session_id IN (SELECT id FROM match_sessions WHERE tenant_id=1 AND pool_id=?)",
		"DELETE FROM match_records WHERE tenant_id=1 AND pool_id=?",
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

	got, err := s.GetSessionByRequest(matchCtx(), &matchpb.GetSessionByRequestRequest{RequestId: requestID, UserId: 1})
	if err != nil {
		t.Fatalf("get session by request: %v", err)
	}
	if got.Session.Id != sessionID || len(got.Session.Awards) != 1 {
		t.Fatalf("unexpected session: %+v", got.Session)
	}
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
