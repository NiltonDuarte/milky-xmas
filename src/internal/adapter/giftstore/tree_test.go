package giftstore

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/NiltonDuarte/milky-xmas/src/internal/core"
)

func TestTreePersistsAndChecksRevision(t *testing.T) {
	path := filepath.Join(t.TempDir(), "tree.sqlite")
	store, err := OpenSQLite(t.Context(), path)
	if err != nil {
		t.Fatal(err)
	}
	if tree, revision, err := store.LoadTree(t.Context(), "s"); err != nil || revision != 0 || !tree.Since.IsZero() {
		t.Fatalf("missing tree = %+v, %d, %v", tree, revision, err)
	}
	now := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	first, err := core.Tree{}.Water(core.DefaultTreeRules(), now, "alice")
	if err != nil {
		t.Fatal(err)
	}
	if saved, err := store.SaveTree(t.Context(), "s", 0, first); !saved || err != nil {
		t.Fatalf("first save = %v, %v", saved, err)
	}
	if saved, err := store.SaveTree(t.Context(), "s", 0, first); saved || err != nil {
		t.Fatalf("stale first save = %v, %v", saved, err)
	}
	second, err := first.Water(core.DefaultTreeRules(), now.Add(time.Hour), "bob")
	if err != nil {
		t.Fatal(err)
	}
	if saved, err := store.SaveTree(t.Context(), "s", 1, second); !saved || err != nil {
		t.Fatalf("second save = %v, %v", saved, err)
	}
	if saved, err := store.SaveTree(t.Context(), "s", 1, second); saved || err != nil {
		t.Fatalf("stale second save = %v, %v", saved, err)
	}
	store.Close()

	store, err = OpenSQLite(t.Context(), path)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	got, revision, err := store.LoadTree(t.Context(), "s")
	if err != nil || revision != 2 || got.Level != second.Level || got.Waters["alice"] != 1 || got.Waters["bob"] != 1 ||
		!got.Waterings["bob"].Equal(now.Add(time.Hour)) {
		t.Fatalf("reloaded tree = %+v, %d, %v", got, revision, err)
	}
	if other, _, _ := store.LoadTree(t.Context(), "other"); !other.Since.IsZero() {
		t.Fatalf("another server's tree = %+v", other)
	}
}

func TestTreeDecayClockAndReserveSurviveAReload(t *testing.T) {
	path := filepath.Join(t.TempDir(), "tree.sqlite")
	store, err := OpenSQLite(t.Context(), path)
	if err != nil {
		t.Fatal(err)
	}
	rules, now := core.DefaultTreeRules(), time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	rules.DecayPercent = 3
	// Watered half an hour after a loss.
	watered, err := core.Tree{Level: 106, Since: now}.Water(rules, now.Add(30*time.Minute), "alice")
	if err != nil || watered.Level != 108 {
		t.Fatalf("watering = %+v, %v", watered, err)
	}
	if saved, err := store.SaveTree(t.Context(), "s", 0, watered); !saved || err != nil {
		t.Fatalf("save = %v, %v", saved, err)
	}
	store.Close()

	store, err = OpenSQLite(t.Context(), path)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	got, _, err := store.LoadTree(t.Context(), "s")
	if err != nil {
		t.Fatal(err)
	}
	for after, want := range map[time.Duration]int{59 * time.Minute: 108, time.Hour: 105} {
		if level := got.At(rules, now.Add(after)).Level; level != want {
			t.Errorf("level %s after the last loss = %d, want %d", after, level, want)
		}
	}
}

func TestFlamePersistsAndChecksRevision(t *testing.T) {
	path := filepath.Join(t.TempDir(), "flame.sqlite")
	store, err := OpenSQLite(t.Context(), path)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	if flame, revision, err := store.LoadFlame(t.Context(), "s"); err != nil || revision != 0 || !flame.Since.IsZero() {
		t.Fatalf("missing flame = %+v, %d, %v", flame, revision, err)
	}
	now := time.Date(2026, 12, 21, 12, 0, 0, 0, time.UTC)
	rules := core.DefaultFlameRules()
	rules.StartLevel = 50
	first, _, err := core.Flame{}.Burn(rules, now, "alice", 2)
	if err != nil {
		t.Fatal(err)
	}
	if saved, err := store.SaveFlame(t.Context(), "s", 0, first); !saved || err != nil {
		t.Fatalf("first save = %v, %v", saved, err)
	}
	if saved, err := store.SaveFlame(t.Context(), "s", 0, first); saved || err != nil {
		t.Fatalf("stale first save = %v, %v", saved, err)
	}
	second, _, err := first.Burn(core.DefaultFlameRules(), now, "bob", 1)
	if err != nil {
		t.Fatal(err)
	}
	if saved, err := store.SaveFlame(t.Context(), "s", 1, second); !saved || err != nil {
		t.Fatalf("second save = %v, %v", saved, err)
	}
	if saved, err := store.SaveFlame(t.Context(), "s", 1, second); saved || err != nil {
		t.Fatalf("stale second save = %v, %v", saved, err)
	}
	got, revision, err := store.LoadFlame(t.Context(), "s")
	if err != nil || revision != 2 || got.Level != 65 || got.Burned["alice"] != 2 || got.Burned["bob"] != 1 {
		t.Fatalf("loaded flame = %+v, %d, %v", got, revision, err)
	}
	if other, _, _ := store.LoadFlame(t.Context(), "other"); !other.Since.IsZero() {
		t.Errorf("another server's flame = %+v", other)
	}
}
