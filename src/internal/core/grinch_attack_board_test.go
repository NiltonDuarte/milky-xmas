package core

import (
	"testing"
	"time"
)

func TestGrinchAttackBoardRerollsAfterEveryHit(t *testing.T) {
	now := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	fight := Grinch{ID: "fight", Phase: GrinchAttack, StartedAt: now, TimedAt: now, HP: 3000, Board: 0b0101,
		Joined: map[string]bool{"alice": true}, Accepted: map[string]bool{}, PlayerDamage: map[string]int{}}
	rules := testRules
	rules.ClickCooldown = 0
	for i, next := range []uint8{0b0011, 0b0011, 0} { // A repeated or unusable draw still changes the board.
		before := fight.Board
		at := now.Add(time.Duration(i+1) * time.Second)
		fight.Move(rules, GrinchMove{Phase: GrinchAttack, Member: "alice", Slot: 0, RequestID: string(rune('a' + i)), At: at, NextBoard: next})
		if fight.Board == before || fight.Board == 0 || fight.Board == 255 {
			t.Fatalf("hit %d left the board at %08b (was %08b)", i, fight.Board, before)
		}
	}
}

func TestGrinchAttackBoardStaysWhenTheHitIsRefused(t *testing.T) {
	now := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	fight := Grinch{ID: "fight", Phase: GrinchAttack, StartedAt: now, TimedAt: now, HP: 3000, Board: 0b0101,
		Joined: map[string]bool{"alice": true}, Accepted: map[string]bool{}, PlayerDamage: map[string]int{"alice": 100}}
	fight.Move(testRules, GrinchMove{Phase: GrinchAttack, Member: "alice", Slot: 0, RequestID: "x", At: now, NextBoard: 0b0011})
	if fight.Board != 0b0101 {
		t.Fatalf("a fallen player's click changed the board: %08b", fight.Board)
	}
}
