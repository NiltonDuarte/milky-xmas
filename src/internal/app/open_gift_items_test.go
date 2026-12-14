package app

import (
	"testing"
	"time"

	"github.com/NiltonDuarte/milky-xmas/src/internal/core"
)

// itemRolls answers the drop roll of each gift (the 100 sided one) from the list, and every
// other roll with 0.
func itemRolls(chances ...int) func(int) int {
	next := 0
	return func(n int) int {
		if n != 100 {
			return 0
		}
		defer func() { next++ }()
		return chances[next%len(chances)]
	}
}

func openingService(store *giftStoreFixture, random func(int) int) Service {
	return Service{gifts: store, snowmen: store, tuning: core.DefaultTuning(), now: time.Now, random: random}
}

func TestOpenedGiftsDropItemsByRarityChanceAndKeepThemWithTheOpening(t *testing.T) {
	member := Member{ServerID: "s", UserID: "u"}
	for _, step := range []struct {
		rarity core.GiftRarity
		roll   int
		want   int
	}{
		{core.NormalGift, 9, 1}, {core.NormalGift, 10, 0},
		{core.RareGift, 29, 1}, {core.RareGift, 30, 0},
		{core.EpicGift, 99, 1},
	} {
		store := &giftStoreFixture{records: map[Member]core.GiftRecord{member: {Inventory: core.Inventory{Normal: 1, Rare: 1, Epic: 1}}}}
		opened, err := openingService(store, itemRolls(step.roll)).OpenGift(t.Context(), member, step.rarity, 1)
		if err != nil || len(opened.Items) != step.want || len(store.found[member]) != step.want {
			t.Errorf("%s gift with roll %d: items %+v, stored %+v, %v; want %d", step.rarity, step.roll, opened.Items, store.found[member], err, step.want)
		}
	}
}

func TestOpenedGiftsNeverDropTheSameItemTwice(t *testing.T) {
	member := Member{ServerID: "s", UserID: "u"}
	store := &giftStoreFixture{records: map[Member]core.GiftRecord{member: {Inventory: core.Inventory{Epic: 10}}}}
	service := openingService(store, itemRolls(0))
	first, err := service.OpenGift(t.Context(), member, core.EpicGift, 10)
	if err != nil || len(first.Items) != 10 || len(store.found[member]) != 10 {
		t.Fatalf("first opening = %+v, %v", first, err)
	}
	store.records[member] = core.GiftRecord{Inventory: core.Inventory{Epic: 40}}
	second, err := service.OpenGift(t.Context(), member, core.EpicGift, 40)
	total := len(core.FindableSnowmanItems())
	if err != nil || len(second.Items) != total-10 || len(store.found[member]) != total {
		t.Fatalf("second opening found %d, stored %d of %d: %v", len(second.Items), len(store.found[member]), total, err)
	}
	store.records[member] = core.GiftRecord{Inventory: core.Inventory{Epic: 1}}
	if third, err := service.OpenGift(t.Context(), member, core.EpicGift, 1); err != nil || len(third.Items) != 0 {
		t.Fatalf("with everything found, opening dropped %+v, %v", third.Items, err)
	}
}

func TestSnowmanDropChancesFollowTheTuning(t *testing.T) {
	member := Member{ServerID: "s", UserID: "u"}
	store := &giftStoreFixture{records: map[Member]core.GiftRecord{member: {Inventory: core.Inventory{Normal: 2}}}}
	tuning := core.DefaultTuning()
	tuning.SnowmanDrops.Normal = 0
	if opened, err := openingService(store, itemRolls(0)).WithTuning(tuning).OpenGift(t.Context(), member, core.NormalGift, 1); err != nil || len(opened.Items) != 0 {
		t.Fatalf("a 0%% chance dropped %+v, %v", opened.Items, err)
	}
	tuning.SnowmanDrops.Normal = 100
	if opened, err := openingService(store, itemRolls(99)).WithTuning(tuning).OpenGift(t.Context(), member, core.NormalGift, 1); err != nil || len(opened.Items) != 1 {
		t.Fatalf("a 100%% chance dropped %+v, %v", opened.Items, err)
	}
}
