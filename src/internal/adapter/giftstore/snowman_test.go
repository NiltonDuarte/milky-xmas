package giftstore_test

import (
	"path/filepath"
	"testing"

	"github.com/NiltonDuarte/milky-xmas/src/internal/adapter/giftstore"
	"github.com/NiltonDuarte/milky-xmas/src/internal/app"
	"github.com/NiltonDuarte/milky-xmas/src/internal/core"
)

func TestSnowmanIsSavedWithItsPriceOrNotAtAll(t *testing.T) {
	path := filepath.Join(t.TempDir(), "gifts.db")
	store, err := giftstore.OpenSQLite(t.Context(), path)
	if err != nil {
		t.Fatal(err)
	}
	member := app.Member{ServerID: "guild", UserID: "player"}
	if _, found, err := store.LoadSnowman(t.Context(), member); err != nil || found {
		t.Fatalf("new player = %v, %v", found, err)
	}
	start := core.GiftRecord{Inventory: core.Inventory{Snowballs: 8}}
	if saved, err := store.Save(t.Context(), app.GiftUpdate{Member: member, Next: start}); err != nil || !saved {
		t.Fatal(saved, err)
	}
	snowman := core.DefaultSnowman().With(core.SnowmanHat, "santa")
	paid := start
	paid.Inventory.Snowballs = 3

	// A stale save keeps neither the price nor the snowman.
	stale := app.GiftUpdate{Member: member, Previous: core.GiftRecord{Inventory: core.Inventory{Snowballs: 99}}, Next: paid, Snowman: &snowman}
	if saved, err := store.Save(t.Context(), stale); err != nil || saved {
		t.Fatalf("stale save = %v, %v", saved, err)
	}
	if _, found, _ := store.LoadSnowman(t.Context(), member); found {
		t.Fatal("a refused save kept the snowman")
	}

	update := app.GiftUpdate{Member: member, Previous: start, Next: paid, Reason: app.ReasonBuildSnowman, Snowman: &snowman}
	if saved, err := store.Save(t.Context(), update); err != nil || !saved {
		t.Fatalf("save = %v, %v", saved, err)
	}
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}

	reopened, err := giftstore.OpenSQLite(t.Context(), path)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	got, found, err := reopened.LoadSnowman(t.Context(), member)
	if err != nil || !found || got != snowman {
		t.Fatalf("snowman = %+v, %v, %v", got, found, err)
	}
	if record, _ := reopened.Load(t.Context(), member); record.Inventory.Snowballs != 3 {
		t.Fatalf("snowballs = %d, want 3", record.Inventory.Snowballs)
	}

	// A change replaces the snowman and does not need a price.
	next := snowman.With(core.SnowmanEyes, "lashes")
	if saved, err := reopened.Save(t.Context(), app.GiftUpdate{Member: member, Previous: paid, Next: paid, Snowman: &next}); err != nil || !saved {
		t.Fatalf("change = %v, %v", saved, err)
	}
	if got, _, _ := reopened.LoadSnowman(t.Context(), member); got != next {
		t.Fatalf("changed snowman = %+v", got)
	}
}

func TestSnowmanItemsAreKeptWithTheOpeningAndNeverTwice(t *testing.T) {
	store, err := giftstore.OpenSQLite(t.Context(), filepath.Join(t.TempDir(), "gifts.db"))
	if err != nil {
		t.Fatal(err)
	}
	member := app.Member{ServerID: "guild", UserID: "player"}
	other := app.Member{ServerID: "guild", UserID: "other"}
	start := core.GiftRecord{Inventory: core.Inventory{Rare: 2}}
	if saved, err := store.Save(t.Context(), app.GiftUpdate{Member: member, Next: start}); err != nil || !saved {
		t.Fatal(saved, err)
	}
	if got, err := store.LoadSnowmanItems(t.Context(), member); err != nil || len(got) != 0 {
		t.Fatalf("new player = %+v, %v", got, err)
	}
	wings := core.SnowmanItem{Part: core.SnowmanArms, Option: "fairy"}
	hat := core.SnowmanItem{Part: core.SnowmanHat, Option: "scout"}
	opened := start
	opened.Inventory.Rare = 1

	// A stale opening keeps no item.
	stale := app.GiftUpdate{Member: member, Previous: core.GiftRecord{Inventory: core.Inventory{Rare: 9}}, Next: opened, SnowmanItems: []core.SnowmanItem{wings}}
	if saved, err := store.Save(t.Context(), stale); err != nil || saved {
		t.Fatalf("stale save = %v, %v", saved, err)
	}
	if got, _ := store.LoadSnowmanItems(t.Context(), member); len(got) != 0 {
		t.Fatalf("a refused save kept %+v", got)
	}

	update := app.GiftUpdate{Member: member, Previous: start, Next: opened, Reason: app.ReasonOpenGift, SnowmanItems: []core.SnowmanItem{wings, hat}}
	if saved, err := store.Save(t.Context(), update); err != nil || !saved {
		t.Fatalf("opening = %v, %v", saved, err)
	}
	got, err := store.LoadSnowmanItems(t.Context(), member)
	if err != nil || len(got) != 2 || !got[wings] || !got[hat] {
		t.Fatalf("items = %+v, %v", got, err)
	}
	// Saving the same item again is not an error and adds nothing.
	again := app.GiftUpdate{Member: member, Previous: opened, Next: opened, SnowmanItems: []core.SnowmanItem{wings}}
	if saved, err := store.Save(t.Context(), again); err != nil || !saved {
		t.Fatalf("repeat = %v, %v", saved, err)
	}
	if got, _ := store.LoadSnowmanItems(t.Context(), member); len(got) != 2 {
		t.Fatalf("items after the repeat = %+v", got)
	}
	if got, _ := store.LoadSnowmanItems(t.Context(), other); len(got) != 0 {
		t.Fatalf("another player has %+v", got)
	}
}
