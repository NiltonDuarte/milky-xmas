package giftstore

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/NiltonDuarte/milky-xmas/src/internal/core"
)

func TestRestartFlamePutsItOutOnceAndKeepsTheRanking(t *testing.T) {
	store, err := OpenSQLite(t.Context(), filepath.Join(t.TempDir(), "flame.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	now := time.Date(2026, time.December, 28, 17, 0, 0, 0, time.UTC)
	burned := core.Flame{Level: 75, Since: now.Add(-time.Hour), Burned: map[string]int64{"ana": 5}}
	for _, server := range []string{"milky", "other"} {
		if saved, err := store.SaveFlame(t.Context(), server, 0, burned); err != nil || !saved {
			t.Fatalf("seed = %v, %v", saved, err)
		}
	}
	if out, err := store.RestartFlame(t.Context(), "milky", now); err != nil || !out {
		t.Fatalf("restart = %v, %v", out, err)
	}
	flame, revision, err := store.LoadFlame(t.Context(), "milky")
	if err != nil || flame.Level != 0 || !flame.Since.Equal(now) || flame.Burned["ana"] != 5 || revision != 2 {
		t.Fatalf("flame = %+v, %d, %v; want it out with the ranking kept", flame, revision, err)
	}
	if other, _, _ := store.LoadFlame(t.Context(), "other"); other.Level != 75 {
		t.Errorf("another server's flame = %+v", other)
	}
	fed, _, err := flame.Burn(core.DefaultFlameRules(), now, "bia", 1)
	if err != nil {
		t.Fatal(err)
	}
	if saved, err := store.SaveFlame(t.Context(), "milky", revision, fed); err != nil || !saved {
		t.Fatalf("save = %v, %v", saved, err)
	}
	if out, err := store.RestartFlame(t.Context(), "milky", now); err != nil || out {
		t.Fatalf("second restart = %v, %v; want nothing", out, err)
	}
	if flame, _, _ := store.LoadFlame(t.Context(), "milky"); flame.Level != 5 {
		t.Errorf("a later start changed the flame: %+v", flame)
	}
	if out, err := store.RestartFlame(t.Context(), "untouched", now); err != nil || out {
		t.Errorf("a flame nobody touched = %v, %v", out, err)
	}
}
