package giftstore_test

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/NiltonDuarte/milky-xmas/src/internal/adapter/giftstore"
	"github.com/NiltonDuarte/milky-xmas/src/internal/app"
	"github.com/NiltonDuarte/milky-xmas/src/internal/core"
)

func TestOldGrinchGiftsArePaidOnce(t *testing.T) {
	ctx := t.Context()
	store, err := giftstore.OpenSQLite(ctx, filepath.Join(t.TempDir(), "gifts.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	end := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	finish := func(server, scope string, revision int64, fight core.Grinch) {
		t.Helper()
		fight.Phase, fight.EndedAt = core.GrinchWon, end
		if saved, err := store.SaveGrinch(ctx, scope, revision, fight, server, nil); err != nil || !saved {
			t.Fatalf("save fight %s: %v, %v", fight.ID, saved, err)
		}
	}
	finish("guild", "guild:a", 0, core.Grinch{ID: "old", Gifts: map[string]int{"alice": 7}})
	finish("guild", "guild:a", 1, core.Grinch{ID: "new", Gifts: map[string]int{"alice": 5}, GiftsInStocking: true})
	finish("other", "other:a", 0, core.Grinch{ID: "elsewhere", Gifts: map[string]int{"alice": 3}})

	for run, want := range []int{1, 0} { // The second start pays nothing.
		if paid, err := store.PayOldGrinchGifts(ctx, "guild"); err != nil || paid != want {
			t.Fatalf("run %d paid %d players, %v; want %d", run, paid, err, want)
		}
	}
	record, err := store.Load(ctx, app.Member{ServerID: "guild", UserID: "alice"})
	if err != nil {
		t.Fatal(err)
	}
	if record.Inventory != (core.Inventory{Rare: 2, Normal: 1}) {
		t.Errorf("alice's stocking = %+v, want 2 Rare and 1 Normal from the old fight only", record.Inventory)
	}
}
