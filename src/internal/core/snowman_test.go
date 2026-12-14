package core

import (
	"errors"
	"testing"
)

func TestDefaultSnowmanIsAllowedForEveryone(t *testing.T) {
	for _, list := range []AuraList{NeutralList, NiceList, NaughtyList} {
		if err := DefaultSnowman().Check(list, nil); err != nil {
			t.Errorf("default snowman on %q list: %v", list, err)
		}
	}
}

func TestEveryPartHasOptionsWithUniqueIDsThatFitADiscordMenu(t *testing.T) {
	for _, part := range SnowmanParts {
		options := SnowmanOptions(part)
		if len(options) < 2 || len(options) > 25 {
			t.Errorf("%s has %d options, want 2 to 25: a Discord menu holds 25 and the builder keeps one character for each", part, len(options))
		}
		seen := map[string]bool{}
		for _, option := range options {
			if seen[option.ID] {
				t.Errorf("%s repeats %q", part, option.ID)
			}
			seen[option.ID] = true
		}
	}
}

func TestExclusiveHatsNeedTheirList(t *testing.T) {
	for _, step := range []struct {
		hat  string
		list AuraList
		ok   bool
	}{
		{"angel", NiceList, true}, {"angel", NeutralList, false}, {"angel", NaughtyList, false},
		{"horns", NaughtyList, true}, {"horns", NeutralList, false}, {"horns", NiceList, false},
		{"santa", NeutralList, true},
	} {
		err := DefaultSnowman().With(SnowmanHat, step.hat).Check(step.list, allSnowmanItems())
		var listErr SnowmanListError
		if step.ok && err != nil || !step.ok && !errors.As(err, &listErr) {
			t.Errorf("%s on the %q list: %v", step.hat, step.list, err)
		}
	}
	if err := DefaultSnowman().With(SnowmanEyes, "missing").Check(NiceList, nil); !errors.Is(err, ErrSnowmanOption) {
		t.Errorf("unknown option: %v", err)
	}
}

func TestShownLeavesOutAnItemOfAnotherList(t *testing.T) {
	angelHorns := DefaultSnowman().With(SnowmanHat, "angel").With(SnowmanEyes, "lashes")
	if got := angelHorns.Shown(NiceList); got != angelHorns {
		t.Errorf("on the Nice list = %+v", got)
	}
	if got := angelHorns.Shown(NeutralList); got.Hat != SnowmanNone || got.Eyes != "lashes" {
		t.Errorf("off the list = %+v", got)
	}
}

func TestKeptKeepsAHiddenHatWhileOtherPartsChange(t *testing.T) {
	stored := DefaultSnowman().With(SnowmanHat, "angel")
	edit := stored.Shown(NeutralList).With(SnowmanEyes, "lashes")
	if got := edit.Kept(stored, NeutralList); got.Hat != "angel" || got.Eyes != "lashes" {
		t.Errorf("kept = %+v", got)
	}
	if got := edit.With(SnowmanHat, "santa").Kept(stored, NeutralList); got.Hat != "santa" {
		t.Errorf("a new hat is replaced = %+v", got)
	}
	if got := edit.Kept(stored, NiceList); got.Hat != SnowmanNone {
		t.Errorf("on the list the player's own choice stands = %+v", got)
	}
}

func TestPaySnowman(t *testing.T) {
	record := GiftRecord{Inventory: Inventory{Snowballs: 7, YellowSnowballs: 9}}
	paid, err := PaySnowman(record, 5)
	if err != nil || paid.Inventory.Snowballs != 2 || paid.Inventory.YellowSnowballs != 9 {
		t.Fatalf("paid = %+v, %v", paid.Inventory, err)
	}
	_, err = PaySnowman(record, 8)
	var price SnowmanPriceError
	if !errors.Is(err, ErrSnowmanSnowballs) || !errors.As(err, &price) || price.Price != 8 || price.Have != 7 {
		t.Fatalf("not enough = %v", err)
	}
}

func allSnowmanItems() SnowmanItems { return AllSnowmanItems() }

func TestBareFreeAndListItemsAreNotFound(t *testing.T) {
	free := 0
	for _, part := range SnowmanParts {
		options := SnowmanOptions(part)
		if options[0].ID != SnowmanNone || SnowmanFindable(part, SnowmanNone) {
			t.Errorf("the first %s, %q, should leave it bare and not be found", part, options[0].ID)
		}
		for _, option := range options[1:] {
			if option.Free {
				free++
			}
			if want := !option.Exclusive() && !option.Free; SnowmanFindable(part, option.ID) != want {
				t.Errorf("%s %q findable = %v, want %v", part, option.ID, !want, want)
			}
		}
	}
	if free != 6 {
		t.Errorf("%d free options, want the 6 every snowman may start with", free)
	}
	if SnowmanFindable(SnowmanHat, "angel") || SnowmanFindable(SnowmanHat, "horns") || SnowmanFindable(SnowmanEyes, "missing") {
		t.Error("the list hats and unknown options are not found in gifts")
	}
	if got := len(FindableSnowmanItems()); got != 34 {
		t.Errorf("%d items to find, want 34", got)
	}
}

func TestNewSnowmanIsBare(t *testing.T) {
	for _, part := range SnowmanParts {
		if got := DefaultSnowman().Choice(part); got != SnowmanNone {
			t.Errorf("%s = %q, want a bare part", part, got)
		}
	}
}

func TestCheckRefusesAnItemNotFoundYet(t *testing.T) {
	wings := DefaultSnowman().With(SnowmanArms, "fairy")
	var locked SnowmanLockedError
	if err := wings.Check(NeutralList, nil); !errors.As(err, &locked) || locked.Part != SnowmanArms || locked.Option.ID != "fairy" {
		t.Errorf("without the wings: %v", err)
	}
	found := SnowmanItems{{Part: SnowmanArms, Option: "fairy"}: true}
	if err := wings.Check(NeutralList, found); err != nil {
		t.Errorf("with the wings: %v", err)
	}
	// An item for another part does not open the same option of a different part.
	if err := wings.Check(NeutralList, SnowmanItems{{Part: SnowmanEyes, Option: "fairy"}: true}); !errors.As(err, &locked) {
		t.Errorf("fairy eyes are not fairy wings: %v", err)
	}
}

func TestDropSnowmanItemsRollsEachGiftAgainstTheChance(t *testing.T) {
	missing := FindableSnowmanItems()
	_, dropped := DropSnowmanItems(nil, 30, []SnowmanDropRoll{{Chance: 29, Pick: 0}, {Chance: 30, Pick: 0}, {Chance: 0, Pick: 1}})
	if len(dropped) != 2 || dropped[0] != missing[0] || dropped[1] != missing[2] {
		t.Errorf("dropped = %+v, want the first, then the second of those left (pick 1 skips the first one, now found)", dropped)
	}
	if _, dropped := DropSnowmanItems(nil, 0, []SnowmanDropRoll{{Chance: 0}}); len(dropped) != 0 {
		t.Errorf("a 0%% chance dropped %+v", dropped)
	}
	if _, dropped := DropSnowmanItems(nil, 100, []SnowmanDropRoll{{Chance: 99}}); len(dropped) != 1 {
		t.Errorf("a 100%% chance dropped %+v", dropped)
	}
}

func TestDropSnowmanItemsNeverRepeatsAndStopsWhenAllAreFound(t *testing.T) {
	total := len(FindableSnowmanItems())
	rolls := make([]SnowmanDropRoll, total+5)
	found, dropped := DropSnowmanItems(nil, 100, rolls)
	if len(dropped) != total || len(found) != total {
		t.Fatalf("dropped %d of %d items, found %d", len(dropped), total, len(found))
	}
	seen := map[SnowmanItem]bool{}
	for _, item := range dropped {
		if seen[item] {
			t.Errorf("%+v dropped twice", item)
		}
		seen[item] = true
	}
	if _, more := DropSnowmanItems(found, 100, rolls[:1]); len(more) != 0 {
		t.Errorf("dropped %+v with everything found", more)
	}
	// The player's own set is not changed.
	own := SnowmanItems{}
	DropSnowmanItems(own, 100, rolls[:3])
	if len(own) != 0 {
		t.Errorf("the set passed in was changed: %+v", own)
	}
}

func TestSnowmanDropChancesByRarity(t *testing.T) {
	chances := DefaultTuning().SnowmanDrops
	if chances.For(NormalGift) >= chances.For(RareGift) || chances.For(RareGift) >= chances.For(EpicGift) || chances.For(EpicGift) != 100 {
		t.Errorf("defaults = %+v, want normal < rare < epic = 100", chances)
	}
	if chances.For("other") != 0 {
		t.Error("an unknown rarity has no chance")
	}
}
