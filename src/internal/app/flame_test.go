package app

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/NiltonDuarte/milky-xmas/src/internal/core"
)

var flameNow = time.Date(2026, 12, 21, 12, 0, 0, 0, time.UTC)

func flameService(store *giftStoreFixture) Service {
	tuning := core.DefaultTuning()
	tuning.Flame.StartLevel = 50
	return Service{gifts: store, tuning: tuning, now: func() time.Time { return flameNow }, random: func(int) int { return 0 }}
}

func coalOf(coal int64, aura core.Aura) core.GiftRecord {
	return core.GiftRecord{Aura: aura, Inventory: core.Inventory{Coal: coal}}
}

func TestBurnSpendsCoalAndRaisesTheFlame(t *testing.T) {
	member := Member{ServerID: "s", UserID: "u"}
	store := &giftStoreFixture{records: map[Member]core.GiftRecord{member: coalOf(8, 10)}}
	flame := flameService(store).NewFlame(&MemoryFlameStore{})

	got, burning, err := flame.Burn(t.Context(), member, 4)
	if err != nil || burning.Used != 4 || burning.Added != 20 || burning.Left != 4 || got.Level != 70 {
		t.Fatalf("burn = %+v, %+v, %v; want 4 pieces, +20, 70%%", got, burning, err)
	}
	if record := store.records[member]; record.Inventory.Coal != 4 || record.Aura != 10 {
		t.Errorf("player after burning = %+v, want 4 Coal and the aura still 10", record)
	}
	if view, err := flame.View(t.Context(), "s"); err != nil || view.Level != 70 || view.Burned["u"] != 4 {
		t.Errorf("view = %+v, %v", view, err)
	}
	if other, _ := flame.View(t.Context(), "other"); other.Level != 50 {
		t.Errorf("another server's flame = %d%%, want 50%%", other.Level)
	}
}

func TestBurnOnlyUsesWhatFits(t *testing.T) {
	member := Member{ServerID: "s", UserID: "u"}
	store := &giftStoreFixture{records: map[Member]core.GiftRecord{member: coalOf(5, 0)}}
	flames := &MemoryFlameStore{}
	flames.SaveFlame(t.Context(), "s", 0, core.Flame{Level: 92, Since: flameNow})
	flame := flameService(store).NewFlame(flames)

	got, burning, err := flame.Burn(t.Context(), member, 5)
	if err != nil || burning.Used != 2 || got.Level != 100 || store.records[member].Inventory.Coal != 3 {
		t.Fatalf("burn = %+v, %+v, %v; coal left %d; want 2 used, 100%%, 3 left", got, burning, err, store.records[member].Inventory.Coal)
	}
	if _, _, err := flame.Burn(t.Context(), member, 1); !errors.Is(err, core.ErrFlameFull) || store.records[member].Inventory.Coal != 3 {
		t.Errorf("burn on a full flame = %v, coal %d; want ErrFlameFull and 3 Coal", err, store.records[member].Inventory.Coal)
	}
}

func TestBurnRefusals(t *testing.T) {
	member := Member{ServerID: "s", UserID: "u"}
	store := &giftStoreFixture{records: map[Member]core.GiftRecord{member: coalOf(2, 0)}}
	flame := flameService(store).NewFlame(&MemoryFlameStore{})

	var notEnough NotEnoughCoalError
	if _, _, err := flame.Burn(t.Context(), member, 5); !errors.As(err, &notEnough) || notEnough.Have != 2 {
		t.Errorf("burn of 5 with 2 Coal = %v, want NotEnoughCoalError{2}", err)
	}
	if _, _, err := flame.Burn(t.Context(), member, 0); !errors.Is(err, core.ErrBurnQuantity) {
		t.Errorf("burn of 0 = %v, want ErrBurnQuantity", err)
	}
	if _, _, err := flame.Burn(t.Context(), member, -1); !errors.Is(err, core.ErrBurnQuantity) {
		t.Errorf("burn of -1 = %v, want ErrBurnQuantity", err)
	}
	if _, _, err := flame.Burn(t.Context(), Member{}, 1); !errors.Is(err, ErrInvalidRecipient) {
		t.Errorf("burn without a member = %v", err)
	}
	empty := &giftStoreFixture{records: map[Member]core.GiftRecord{}}
	if _, _, err := flameService(empty).NewFlame(&MemoryFlameStore{}).Burn(t.Context(), member, 1); !errors.Is(err, ErrNoCoal) {
		t.Errorf("burn with no Coal = %v, want ErrNoCoal", err)
	}
	if view, _ := flame.View(t.Context(), "s"); view.Level != 50 || len(view.Burned) != 0 {
		t.Errorf("refusals changed the flame: %+v", view)
	}
	if got := store.records[member].Inventory.Coal; got != 2 {
		t.Errorf("refusals changed the Coal: %d", got)
	}
}

func TestBurnAfterTheEventIsRefused(t *testing.T) {
	member := Member{ServerID: "s", UserID: "u"}
	store := &giftStoreFixture{records: map[Member]core.GiftRecord{member: coalOf(3, 0)}}
	service := flameService(store)
	service.now = func() time.Time { return core.TreeEventEnd.Add(time.Hour) }
	if _, _, err := service.NewFlame(&MemoryFlameStore{}).Burn(t.Context(), member, 1); !errors.Is(err, core.ErrFlameEventOver) || store.records[member].Inventory.Coal != 3 {
		t.Errorf("burn after the event = %v, coal %d; want ErrFlameEventOver and 3 Coal", err, store.records[member].Inventory.Coal)
	}
}

// flakyFlames loses the first saves, as a race with another player would, or fails them.
type flakyFlames struct {
	MemoryFlameStore
	lose int
	fail error
}

func (store *flakyFlames) SaveFlame(ctx context.Context, server string, revision int64, flame core.Flame) (bool, error) {
	if store.fail != nil {
		return false, store.fail
	}
	if store.lose > 0 {
		store.lose--
		return false, nil
	}
	return store.MemoryFlameStore.SaveFlame(ctx, server, revision, flame)
}

func TestBurnGivesTheCoalBackWhenTheFlameIsNotSaved(t *testing.T) {
	member := Member{ServerID: "s", UserID: "u"}
	store := &giftStoreFixture{records: map[Member]core.GiftRecord{member: coalOf(5, 0)}}
	broken := errors.New("disk full")
	flame := flameService(store).NewFlame(&flakyFlames{fail: broken})
	if _, _, err := flame.Burn(t.Context(), member, 3); !errors.Is(err, broken) {
		t.Fatalf("burn = %v, want the save error", err)
	}
	if got := store.records[member].Inventory.Coal; got != 5 {
		t.Errorf("Coal after a failed save = %d, want the 5 given back", got)
	}
}

func TestBurnTriesAgainAfterALostSave(t *testing.T) {
	member := Member{ServerID: "s", UserID: "u"}
	store := &giftStoreFixture{records: map[Member]core.GiftRecord{member: coalOf(5, 0)}}
	flame := flameService(store).NewFlame(&flakyFlames{lose: 2})
	got, burning, err := flame.Burn(t.Context(), member, 3)
	if err != nil || burning.Used != 3 || got.Level != 65 || store.records[member].Inventory.Coal != 2 {
		t.Fatalf("burn = %+v, %+v, %v; coal %d; want 3 used, 65%%, 2 left", got, burning, err, store.records[member].Inventory.Coal)
	}
}
