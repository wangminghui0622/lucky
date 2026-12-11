package match

import (
	"fmt"
	"testing"
	"time"

	matchpb "lucky/apps/gacha/match"
)

func TestMatchSessionStateIsAuthoritative(t *testing.T) {
	s := testMatchServer(t)
	poolID := createMatchPool(t, s)
	requestID := fmt.Sprintf("match-authority-%d", time.Now().UnixNano())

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

	// Legacy table falls behind; reads must still use game_sessions.
	if err := s.db.Exec(`UPDATE match_sessions SET state=? WHERE tenant_id=1 AND id=?`,
		MatchSessionAwaitingDestiny, sessionID).Error; err != nil {
		t.Fatalf("corrupt legacy state: %v", err)
	}
	got, err := s.GetSession(matchCtx(), &matchpb.GetSessionRequest{SessionId: sessionID, UserId: 1})
	if err != nil {
		t.Fatalf("get session: %v", err)
	}
	if got.Session.State != matchpb.SessionState_SESSION_STATE_PLAYING {
		t.Fatalf("expected PLAYING from game_sessions, got %v", got.Session.State)
	}

	// Legacy table ahead; forward resync should advance the projection.
	if err := s.db.Exec(`UPDATE match_sessions SET state=? WHERE tenant_id=1 AND id=?`,
		MatchSessionPlaying, sessionID).Error; err != nil {
		t.Fatalf("set legacy state: %v", err)
	}
	if err := s.db.Exec(`UPDATE game_sessions SET state=? WHERE tenant_id=1 AND mode='match' AND request_id=?`,
		MatchSessionAwaitingDestiny, requestID).Error; err != nil {
		t.Fatalf("corrupt projection: %v", err)
	}
	changed, err := s.ResyncMatchSession(matchCtx(), requestID, MatchSessionAwaitingDestiny)
	if err != nil || !changed {
		t.Fatalf("resync match session: changed=%v err=%v", changed, err)
	}
	var state int32
	if err := s.db.Raw(`SELECT state FROM game_sessions
		WHERE tenant_id=1 AND mode='match' AND request_id=?`, requestID).Scan(&state).Error; err != nil {
		t.Fatalf("reload projection: %v", err)
	}
	if state != MatchSessionPlaying {
		t.Fatalf("expected projection PLAYING after resync, got %d", state)
	}

	// Stale session sweep should expire idle sessions.
	if err := s.db.Exec(`UPDATE game_sessions SET updated_at = '2000-01-01 00:00:00'
		WHERE tenant_id=1 AND mode='match' AND request_id=?`, requestID).Error; err != nil {
		t.Fatalf("age session: %v", err)
	}
	expired, err := s.ExpireStaleSessions(matchCtx(), 120, 10)
	if err != nil || expired == 0 {
		t.Fatalf("expire stale sessions: expired=%d err=%v", expired, err)
	}
	if err := s.db.Raw(`SELECT state FROM game_sessions
		WHERE tenant_id=1 AND mode='match' AND request_id=?`, requestID).Scan(&state).Error; err != nil {
		t.Fatalf("reload stale projection: %v", err)
	}
	if state != MatchSessionExpired {
		t.Fatalf("expected stale session EXPIRED, got %d", state)
	}
}

func TestGetChampionCompatibility(t *testing.T) {
	s := testMatchServer(t)
	resp, err := s.GetChampion(matchCtx(), &matchpb.GetChampionRequest{PoolId: 1, UserId: 1})
	if err != nil {
		t.Fatalf("get champion: %v", err)
	}
	if resp.Champion == nil || resp.Champion.Exists {
		t.Fatalf("expected empty legacy champion, got %+v", resp.Champion)
	}
}
