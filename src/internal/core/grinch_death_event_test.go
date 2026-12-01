package core

import (
	"testing"
	"time"
)

func TestGrinchRecordsTheDeathOfAPlayer(t *testing.T) {
	rules := DefaultTuning().Grinch
	fight := Grinch{PlayerDamage: map[string]int{"alice": 80}, Joined: map[string]bool{"alice": true, "bob": true}}
	fight.hurt(rules, GrinchMove{Member: "alice", At: time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)}, 20)
	if last := fight.BossFeed[len(fight.BossFeed)-1]; last.Kind != EventDown || last.Member != "alice" {
		t.Fatalf("last event = %+v", last)
	}
	fight.hurt(rules, GrinchMove{Member: "bob"}, 20)
	if last := fight.BossFeed[len(fight.BossFeed)-1]; last.Kind != EventMiss {
		t.Fatalf("a hit that leaves HP recorded %+v", last)
	}
}
