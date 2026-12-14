package app

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/NiltonDuarte/milky-xmas/src/internal/core"
)

func snowmanService(store *giftStoreFixture) Service {
	return Service{gifts: store, snowmen: store, tuning: priceFive(), now: time.Now, random: func(int) int { return 0 }}
}

// found gives the member items as if they had come from gifts.
func found(store *giftStoreFixture, member Member, items ...core.SnowmanItem) {
	if store.found == nil {
		store.found = map[Member]core.SnowmanItems{}
	}
	store.found[member] = core.SnowmanItems{}
	for _, item := range items {
		store.found[member][item] = true
	}
}

func TestFirstSnowmanCostsTheSnowballsAndLaterChangesAreFree(t *testing.T) {
	member := Member{ServerID: "s", UserID: "u"}
	store := &giftStoreFixture{records: map[Member]core.GiftRecord{member: {Inventory: core.Inventory{Snowballs: 12, YellowSnowballs: 3}}}}
	found(store, member, core.SnowmanItem{Part: core.SnowmanHat, Option: "santa"}, core.SnowmanItem{Part: core.SnowmanHat, Option: "antlers"})
	service := snowmanService(store)

	built, err := service.BuildSnowman(t.Context(), member, core.DefaultSnowman().With(core.SnowmanHat, "santa"))
	if err != nil || !built.First || built.Charged != 5 || built.Snowballs != 7 {
		t.Fatalf("first build = %+v, %v", built, err)
	}
	if got := store.records[member].Inventory; got.Snowballs != 7 || got.YellowSnowballs != 3 {
		t.Fatalf("inventory = %+v, want 7 normal and the 3 yellow untouched", got)
	}

	changed, err := service.BuildSnowman(t.Context(), member, core.DefaultSnowman().With(core.SnowmanHat, "antlers"))
	if err != nil || changed.First || changed.Charged != 0 || store.records[member].Inventory.Snowballs != 7 {
		t.Fatalf("change = %+v, %v, inventory %+v", changed, err, store.records[member].Inventory)
	}
	if store.snowmen[member].Hat != "antlers" {
		t.Fatalf("saved = %+v", store.snowmen[member])
	}
}

func TestSnowmanNeedsEnoughNormalSnowballs(t *testing.T) {
	member := Member{ServerID: "s", UserID: "u"}
	store := &giftStoreFixture{records: map[Member]core.GiftRecord{member: {Inventory: core.Inventory{Snowballs: 4, YellowSnowballs: 50}}}}
	_, err := snowmanService(store).BuildSnowman(t.Context(), member, core.DefaultSnowman())
	var price core.SnowmanPriceError
	if !errors.As(err, &price) || price.Price != 5 || price.Have != 4 {
		t.Fatalf("error = %v", err)
	}
	if _, saved := store.snowmen[member]; saved || store.records[member].Inventory.Snowballs != 4 {
		t.Fatalf("a refused build changed something: %+v %+v", store.snowmen, store.records[member])
	}
}

func TestExclusiveHatIsRefusedWithoutChargingAndAllowedOnTheList(t *testing.T) {
	member := Member{ServerID: "s", UserID: "u"}
	store := &giftStoreFixture{records: map[Member]core.GiftRecord{member: {Inventory: core.Inventory{Snowballs: 9}}}}
	service := snowmanService(store)
	angelHorns := core.DefaultSnowman().With(core.SnowmanHat, "angel")

	var listErr core.SnowmanListError
	if _, err := service.BuildSnowman(t.Context(), member, angelHorns); !errors.As(err, &listErr) || store.records[member].Inventory.Snowballs != 9 {
		t.Fatalf("neutral player: %v, %+v", err, store.records[member])
	}
	store.records[member] = core.GiftRecord{Inventory: core.Inventory{Snowballs: 9}, Aura: 30}
	if _, err := service.BuildSnowman(t.Context(), member, angelHorns); err != nil {
		t.Fatalf("Nice player: %v", err)
	}
}

func TestViewSnowmanHidesTheAngelHornsOfSomeoneWhoLeftTheList(t *testing.T) {
	member := Member{ServerID: "s", UserID: "u"}
	store := &giftStoreFixture{records: map[Member]core.GiftRecord{member: {Inventory: core.Inventory{Snowballs: 9}, Aura: 30}}}
	found(store, member, core.SnowmanItem{Part: core.SnowmanEyes, Option: "lashes"})
	service := snowmanService(store)
	if sheet, err := service.ViewSnowman(t.Context(), member); err != nil || sheet.Saved || sheet.Price != 5 || sheet.Snowballs != 9 || sheet.List != core.NiceList {
		t.Fatalf("new player = %+v, %v", sheet, err)
	}
	if _, err := service.BuildSnowman(t.Context(), member, core.DefaultSnowman().With(core.SnowmanHat, "angel")); err != nil {
		t.Fatal(err)
	}

	store.records[member] = core.GiftRecord{Inventory: core.Inventory{Snowballs: 4}, Aura: 3}
	sheet, err := service.ViewSnowman(t.Context(), member)
	if err != nil || !sheet.Saved || sheet.Snowman.Hat != core.SnowmanNone {
		t.Fatalf("off the list = %+v, %v", sheet, err)
	}
	// Changing another part while off the list keeps the angel horns for when the player returns.
	if _, err := service.BuildSnowman(t.Context(), member, sheet.Snowman.With(core.SnowmanEyes, "lashes")); err != nil {
		t.Fatal(err)
	}
	store.records[member] = core.GiftRecord{Inventory: core.Inventory{Snowballs: 4}, Aura: 30}
	if sheet, _ := service.ViewSnowman(t.Context(), member); sheet.Snowman.Hat != "angel" || sheet.Snowman.Eyes != "lashes" {
		t.Fatalf("back on the list = %+v", sheet.Snowman)
	}
}

func TestSnowmanPriceFollowsTheTuning(t *testing.T) {
	member := Member{ServerID: "s", UserID: "u"}
	store := &giftStoreFixture{records: map[Member]core.GiftRecord{member: {Inventory: core.Inventory{Snowballs: 12}}}}
	tuning := priceFive()
	tuning.SnowmanPrice = 10
	built, err := snowmanService(store).WithTuning(tuning).BuildSnowman(t.Context(), member, core.DefaultSnowman())
	if err != nil || built.Charged != 10 || built.Snowballs != 2 {
		t.Fatalf("built = %+v, %v", built, err)
	}
}

func TestSnowmanLoadFailureIsReported(t *testing.T) {
	member := Member{ServerID: "s", UserID: "u"}
	store := &giftStoreFixture{records: map[Member]core.GiftRecord{}, loadError: errors.New("disk gone")}
	if _, err := snowmanService(store).ViewSnowman(context.Background(), member); err == nil {
		t.Fatal("expected an error")
	}
	if _, err := snowmanService(store).BuildSnowman(context.Background(), Member{}, core.DefaultSnowman()); !errors.Is(err, ErrInvalidRecipient) {
		t.Fatalf("empty member = %v", err)
	}
}

func TestSnowmanRefusesItemsNotFoundYetWithoutCharging(t *testing.T) {
	member := Member{ServerID: "s", UserID: "u"}
	store := &giftStoreFixture{records: map[Member]core.GiftRecord{member: {Inventory: core.Inventory{Snowballs: 9}}}}
	found(store, member, core.SnowmanItem{Part: core.SnowmanArms, Option: "wings"})
	service := snowmanService(store)

	var locked core.SnowmanLockedError
	_, err := service.BuildSnowman(t.Context(), member, core.DefaultSnowman().With(core.SnowmanArms, "fairy"))
	if !errors.As(err, &locked) || locked.Option.ID != "fairy" || store.records[member].Inventory.Snowballs != 9 {
		t.Fatalf("fairy wings not found: %v, %+v", err, store.records[member])
	}
	if _, err := service.BuildSnowman(t.Context(), member, core.DefaultSnowman().With(core.SnowmanArms, "wings")); err != nil {
		t.Fatalf("the bat wings were found: %v", err)
	}
	sheet, err := service.ViewSnowman(t.Context(), member)
	if err != nil || !sheet.Found.Owns(core.SnowmanArms, "wings") || sheet.Found.Owns(core.SnowmanArms, "fairy") {
		t.Fatalf("sheet = %+v, %v", sheet, err)
	}
}

func TestUnlockAllLetsEveryoneUseEveryItemButStillRecordsDrops(t *testing.T) {
	member := Member{ServerID: "s", UserID: "u"}
	store := &giftStoreFixture{records: map[Member]core.GiftRecord{member: {Inventory: core.Inventory{Snowballs: 9, Epic: 1}}}}
	tuning := priceFive()
	tuning.SnowmanUnlockAll = true
	service := snowmanService(store).WithTuning(tuning)

	if _, err := service.BuildSnowman(t.Context(), member, core.DefaultSnowman().With(core.SnowmanArms, "fairy").With(core.SnowmanHat, "scout")); err != nil {
		t.Fatalf("nothing found, everything unlocked: %v", err)
	}
	sheet, err := service.ViewSnowman(t.Context(), member)
	if err != nil || !sheet.Found.Owns(core.SnowmanEyes, "fairy") {
		t.Fatalf("sheet = %+v, %v", sheet, err)
	}
	// The list-only hats still need their list.
	var listErr core.SnowmanListError
	if _, err := service.BuildSnowman(t.Context(), member, core.DefaultSnowman().With(core.SnowmanHat, "angel")); !errors.As(err, &listErr) {
		t.Fatalf("angel horns on the neutral list: %v", err)
	}
	// Opening gifts still finds items, so the drops can be tried.
	if opened, err := service.OpenGift(t.Context(), member, core.EpicGift, 1); err != nil || len(opened.Items) != 1 {
		t.Fatalf("opened = %+v, %v", opened, err)
	}
}

// priceFive is the default tuning with the build price these tests were written for.
func priceFive() core.Tuning {
	tuning := core.DefaultTuning()
	tuning.SnowmanPrice = 5
	return tuning
}
