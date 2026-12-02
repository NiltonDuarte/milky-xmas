package core

import (
	"maps"
	"testing"
)

func TestGrinchGiftFollowsThePoints(t *testing.T) {
	for points, want := range map[int]GiftRarity{1: NormalGift, 2: NormalGift, 3: RareGift, 4: RareGift, 5: EpicGift} {
		if got := GrinchGiftRarity(points); got != want {
			t.Errorf("%d points = %s, want %s", points, got, want)
		}
	}
	inventory := Inventory{}.AddGrinchReward(GrinchReward{Gift: EpicGift})
	if inventory != (Inventory{Epic: 1}) {
		t.Errorf("an Epic pick = %+v", inventory)
	}
}

func TestUnpaidGrinchGiftsEstimateTheOldPicks(t *testing.T) {
	fights := []Grinch{
		{Gifts: map[string]int{"alice": 7, "bob": 2}},            // 7 = 2 Rare + 1 Normal
		{Gifts: map[string]int{"alice": 3}},                      // per fight: 1 Rare
		{Gifts: map[string]int{"bob": 9}, GiftsInStocking: true}, // already paid
	}
	want := map[string]Inventory{"alice": {Rare: 3, Normal: 1}, "bob": {Normal: 2}}
	if got := UnpaidGrinchGifts(fights); !maps.Equal(got, want) {
		t.Errorf("owed = %+v, want %+v", got, want)
	}
}
