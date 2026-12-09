package match

import "testing"

func TestTerminalAtNineSlotsWithoutPair(t *testing.T) {
	session := &sessionRow{MaxPairCount: 5, DestinyPattern: 1}
	state := &roundState{
		Hand:             []int32{1, 7, 13, 19, 25, 31, 37, 43, 49},
		AvailableDestiny: 1,
		DrawPos:          9,
		Deck:             make([]int32, 54),
	}
	if !terminal(session, state) {
		t.Fatal("9 slots full without pair must be terminal")
	}
}

func TestTerminalAllowsDestinyDrawBeforeNineSlots(t *testing.T) {
	session := &sessionRow{MaxPairCount: 5, DestinyPattern: 1}
	state := &roundState{
		Hand:             []int32{1, 7, 13, 19, 25, 31, 37, 43},
		AvailableDestiny: 1,
		DrawPos:          9,
		Deck:             make([]int32, 54),
	}
	if terminal(session, state) {
		t.Fatal("8 slots with destiny available should not be terminal")
	}
}

func TestRollBuffOffered(t *testing.T) {
	if got := rollBuffOffered(`{"buffChanceBps":0}`); got != 0 {
		t.Fatalf("chance 0 should not offer buff, got %d", got)
	}
	if got := rollBuffOffered(``); got != 1 {
		t.Fatalf("missing chance should default to offer, got %d", got)
	}
	if got := rollBuffOffered(`{"buffChanceBps":10000}`); got != 1 {
		t.Fatalf("chance 10000 should offer buff, got %d", got)
	}
}

func TestDestinyPairBonus(t *testing.T) {
	session := &sessionRow{DestinyPattern: 3}
	if got := destinyPairBonus(session, 3); got != 0 {
		t.Fatalf("no buff and no second destiny should not add, got %d", got)
	}
	if got := destinyPairBonus(session, 4); got != 0 {
		t.Fatalf("non-destiny pattern should not add, got %d", got)
	}
	session.BuffActive = 1
	if got := destinyPairBonus(session, 3); got != 1 {
		t.Fatalf("buff active should add 1, got %d", got)
	}
	session.BuffActive = 0
	session.SecondDestinyPattern = 3
	if got := destinyPairBonus(session, 3); got != 1 {
		t.Fatalf("matching second destiny should add 1, got %d", got)
	}
	session.BuffActive = 1
	if got := destinyPairBonus(session, 3); got != 1 {
		t.Fatalf("buff and second destiny should not double-add, got %d", got)
	}
}

func TestDrawOneCardAndBuffCount(t *testing.T) {
	session := &sessionRow{MaxPairCount: 5, DestinyPattern: 1}
	state := &roundState{
		Hand:             []int32{11, 12, 13, 14, 15, 16, 17, 18},
		AvailableDestiny: 0,
		DrawPos:          9,
		Deck:             append(make([]int32, 9), 1),
	}
	drawOneCard(state, session)
	if len(state.Hand) != 9 {
		t.Fatalf("expected 9 cards after draw, got %d", len(state.Hand))
	}
	if state.AvailableDestiny != 1 {
		t.Fatalf("expected destiny +1, got %d", state.AvailableDestiny)
	}
}
