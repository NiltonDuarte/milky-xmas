package app

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/NiltonDuarte/milky-xmas/src/internal/core"
)

func TestTreeWaterAndView(t *testing.T) {
	now := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	tree := NewTree(&MemoryTreeStore{}, func() time.Time { return now })
	alice := Member{ServerID: "s1", UserID: "alice"}
	if got, err := tree.View(t.Context(), "s1"); err != nil || got.Level != core.TreeStartLevel {
		t.Fatalf("new view = %+v, %v", got, err)
	}
	if got, _, err := tree.Water(t.Context(), alice); err != nil || got.Level != 12 {
		t.Fatalf("water = %+v, %v", got, err)
	}
	if _, _, err := tree.Water(t.Context(), alice); !errors.Is(err, core.ErrTreeCooldown) {
		t.Fatalf("early water = %v", err)
	}
	if got, _ := tree.View(t.Context(), "s2"); got.Level != core.TreeStartLevel {
		t.Fatalf("another server's tree = %+v", got)
	}
	now = now.Add(2 * time.Hour)
	if got, _ := tree.View(t.Context(), "s1"); got.Level != 10 {
		t.Fatalf("view after two hours = %+v", got)
	}
	if got, _, err := tree.Water(t.Context(), alice); err != nil || got.Level != 12 || got.Waters["alice"] != 2 {
		t.Fatalf("water after the cooldown = %+v, %v", got, err)
	}
	if _, _, err := tree.Water(t.Context(), Member{}); err == nil {
		t.Fatal("water without a member succeeded")
	}
}

func TestTreeWaterKeepsEveryConcurrentWatering(t *testing.T) {
	now := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	tree := NewTree(&MemoryTreeStore{}, func() time.Time { return now })
	var wg sync.WaitGroup
	for i := range 20 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, _, err := tree.Water(context.Background(), Member{ServerID: "s", UserID: string(rune('a' + i))}); err != nil {
				t.Errorf("water %d: %v", i, err)
			}
		}()
	}
	wg.Wait()
	got, _ := tree.View(t.Context(), "s")
	total := 0
	for _, count := range got.Waters {
		total += count
	}
	if total != 20 || got.Level != core.TreeStartLevel+20*core.TreeWaterPoints {
		t.Fatalf("after 20 concurrent waterings: level %d, %d waterings", got.Level, total)
	}
}

func TestTreeCannotBeWateredAfterTheEvent(t *testing.T) {
	now := core.TreeEventEnd.Add(-time.Minute)
	tree := NewTree(&MemoryTreeStore{}, func() time.Time { return now })
	if _, _, err := tree.Water(t.Context(), Member{ServerID: "s", UserID: "alice"}); err != nil {
		t.Fatalf("water before the end = %v", err)
	}
	now = core.TreeEventEnd
	got, _, err := tree.Water(t.Context(), Member{ServerID: "s", UserID: "bob"})
	if !errors.Is(err, core.ErrTreeEventOver) || got.Level != core.TreeStartLevel+core.TreeWaterPoints {
		t.Fatalf("water at the end = %+v, %v", got, err)
	}
	if view, _ := tree.View(t.Context(), "s"); view.Level != got.Level || view.Waters["bob"] != 0 {
		t.Fatalf("view after the end = %+v", view)
	}
}

func TestWateringFollowsThePlayersSide(t *testing.T) {
	now := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	players := &giftStoreFixture{records: make(map[Member]core.GiftRecord)}
	service := Service{gifts: players, tuning: core.DefaultTuning()}
	tree := service.RewardTree(NewTree(&MemoryTreeStore{}, func() time.Time { return now }))
	alice := Member{ServerID: "s", UserID: "alice"}
	for _, tt := range []struct {
		name               string
		aura, deeds, after core.Aura
		addedWater         int
	}{
		{"good side", 4, 1, 5, 2},
		{"bad side", -4, -1, -5, 2},
		{"top of the middle", 3, 0, 3, 2},
		{"bottom of the middle", -3, 0, -3, 2},
		{"zero", 0, 0, 0, 2},
		{"Naughty list waters less and sinks", -30, -1, -31, 1},
		{"Nice list waters more and rises", 30, 1, 31, 3},
		{"bottom of the scale", core.AuraMin, 0, core.AuraMin, 1},
		{"top of the scale", core.AuraMax, 0, core.AuraMax, 3},
	} {
		now = now.Add(time.Hour)
		players.records[alice] = core.GiftRecord{Aura: tt.aura}
		_, did, err := tree.Water(t.Context(), alice)
		if err != nil || did.Deeds != int(tt.deeds) || did.Added != tt.addedWater || players.records[alice].Aura != tt.after {
			t.Errorf("%s: water at %d = %+v, %v, aura %d; want deeds %d, +%d%%, aura %d",
				tt.name, tt.aura, did, err, players.records[alice].Aura, tt.deeds, tt.addedWater, tt.after)
		}
	}

	// The daily limit stops the bad deed too.
	now = now.Add(time.Hour)
	day := now.In(core.EventZone).Format(time.DateOnly)
	players.records[alice] = core.GiftRecord{Aura: -10, AuraDay: day, AuraLowered: 15}
	if _, did, err := tree.Water(t.Context(), alice); err != nil || did.Deeds != 0 || players.records[alice].Aura != -10 {
		t.Errorf("water at the daily limit = %+v, %v, aura %d", did, err, players.records[alice].Aura)
	}

	// A refused watering moves nothing.
	if _, did, err := tree.Water(t.Context(), alice); !errors.Is(err, core.ErrTreeCooldown) || did.Deeds != 0 || players.records[alice].Aura != -10 {
		t.Errorf("refused water = %+v, %v", did, err)
	}

	// Without the aura the watering still counts, as no deed.
	now = now.Add(time.Hour)
	players.records[alice], players.saveError = core.GiftRecord{Aura: -10}, errors.New("disk full")
	if got, did, err := tree.Water(t.Context(), alice); !errors.Is(err, ErrDeedNotSaved) || did.Deeds != 0 || got.Waters["alice"] != 11 {
		t.Errorf("water with a failing aura save = %+v, %+v, %v", got.Waters, did, err)
	}
	now = now.Add(time.Hour)
	players.saveError, players.loadError = nil, errors.New("disk gone")
	got, did, err := tree.Water(t.Context(), alice)
	if !errors.Is(err, ErrDeedNotSaved) || did.Deeds != 0 || got.Waters["alice"] != 12 || got.NeutralWaters["alice"] != 4 {
		t.Errorf("water with a failing aura load = %+v, %+v, %v", got, did, err)
	}
	// The leaderboards count the side, even where the aura could not move: -4, -30, -50, and twice -10.
	if got.BadWaters["alice"] != 5 {
		t.Errorf("bad waterings = %d, want 5", got.BadWaters["alice"])
	}
}
