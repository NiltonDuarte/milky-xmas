package app

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/NiltonDuarte/milky-xmas/src/internal/core"
)

// ReasonBurnCoal is the history reason of Coal thrown into the demon's flame.
const ReasonBurnCoal Reason = "burn_coal"

// FlameStore keeps the server's flame.
type FlameStore interface {
	// LoadFlame returns the server's flame and its revision. A missing flame is the zero value at revision 0.
	LoadFlame(context.Context, string) (core.Flame, int64, error)
	// SaveFlame stores the flame only if the stored revision still matches.
	SaveFlame(context.Context, string, int64, core.Flame) (bool, error)
}

// ErrNoCoal reports that the player has no Coal to burn.
var ErrNoCoal = errors.New("the player has no Coal")

// NotEnoughCoalError reports that the player has some Coal, but fewer pieces than they asked to burn.
type NotEnoughCoalError struct{ Have int64 }

func (e NotEnoughCoalError) Error() string { return "the player has fewer pieces of Coal than asked" }

// Flame owns the shared demon flame use cases.
type Flame struct {
	store   FlameStore
	players GiftStore
	now     func() time.Time
	rules   core.FlameRules
}

// NewFlame returns the flame use case of this service, with the tuning's numbers. Burning spends
// Coal from the players this service stores.
func (service Service) NewFlame(store FlameStore) *Flame {
	return &Flame{store: store, players: service.gifts, now: service.now, rules: service.tuning.Flame}
}

// Rules are the flame numbers this use case applies, for adapters that show them.
func (flame *Flame) Rules() core.FlameRules { return flame.rules }

// Now is the use case's current time, for adapters that show the flame.
func (flame *Flame) Now() time.Time { return flame.now().UTC() }

// View returns the server's flame as it stands now, without changing it.
func (flame *Flame) View(ctx context.Context, server string) (core.Flame, error) {
	stored, _, err := flame.store.LoadFlame(ctx, server)
	return stored.At(flame.rules, flame.now().UTC()), err
}

// Burning is what one burning did.
type Burning struct {
	Used  int   // Pieces of Coal thrown in.
	Added int   // Percent the flame rose.
	Left  int64 // Pieces of Coal the member still has.
}

// Burn throws up to quantity pieces of the member's Coal into the flame. On a refusal it returns
// the current flame with the error: a core flame error, ErrNoCoal or NotEnoughCoalError.
func (flame *Flame) Burn(ctx context.Context, member Member, quantity int) (core.Flame, Burning, error) {
	if member.ServerID == "" || member.UserID == "" {
		return core.Flame{}, Burning{}, ErrInvalidRecipient
	}
	for ctx.Err() == nil {
		stored, revision, err := flame.store.LoadFlame(ctx, member.ServerID)
		if err != nil {
			return core.Flame{}, Burning{}, fmt.Errorf("load flame: %w", err)
		}
		now := flame.now().UTC()
		next, used, err := stored.Burn(flame.rules, now, member.UserID, quantity)
		if err != nil {
			return next, Burning{}, err
		}
		// The Coal is taken first, so it cannot be spent twice, and given back if the flame
		// does not take it.
		left, err := flame.takeCoal(ctx, member, used, quantity)
		if err != nil {
			return stored.At(flame.rules, now), Burning{}, err
		}
		saved, err := flame.store.SaveFlame(ctx, member.ServerID, revision, next)
		if err != nil || !saved {
			if back := flame.giveCoal(ctx, member, used); back != nil {
				err = errors.Join(err, back)
			}
			if err != nil {
				return core.Flame{}, Burning{}, fmt.Errorf("save flame: %w", err)
			}
			continue // Somebody else burned Coal first. Try again on the new flame.
		}
		return next, Burning{Used: used, Added: next.Level - stored.At(flame.rules, now).Level, Left: left}, nil
	}
	return core.Flame{}, Burning{}, ctx.Err()
}

// takeCoal removes pieces of Coal from the member and returns how many are left. asked is how many they asked to burn, so a
// player with fewer is told how many they have.
func (flame *Flame) takeCoal(ctx context.Context, member Member, pieces, asked int) (int64, error) {
	for ctx.Err() == nil {
		record, err := flame.players.Load(ctx, member)
		if err != nil {
			return 0, fmt.Errorf("load Coal: %w", err)
		}
		switch have := record.Inventory.Coal; {
		case have <= 0:
			return 0, ErrNoCoal
		case have < int64(asked):
			return 0, NotEnoughCoalError{Have: have}
		}
		updated := record
		updated.Inventory.Coal -= int64(pieces)
		saved, err := flame.players.Save(ctx, GiftUpdate{Member: member, Previous: record, Next: updated, Reason: ReasonBurnCoal})
		if err != nil {
			return 0, fmt.Errorf("save Coal: %w", err)
		}
		if saved {
			return updated.Inventory.Coal, nil
		}
	}
	return 0, ctx.Err()
}

// giveCoal gives pieces of Coal back to the member.
func (flame *Flame) giveCoal(ctx context.Context, member Member, pieces int) error {
	// The caller's context may be what failed, so the refund gets a moment of its own.
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	for ctx.Err() == nil {
		record, err := flame.players.Load(ctx, member)
		if err != nil {
			return fmt.Errorf("load Coal to give it back: %w", err)
		}
		updated := record
		updated.Inventory.Coal += int64(pieces)
		saved, err := flame.players.Save(ctx, GiftUpdate{Member: member, Previous: record, Next: updated, Reason: ReasonBurnCoal})
		if err != nil {
			return fmt.Errorf("give the Coal back: %w", err)
		}
		if saved {
			return nil
		}
	}
	return ctx.Err()
}

// MemoryFlameStore keeps flames in memory, for the local chat and tests.
type MemoryFlameStore struct {
	mu     sync.Mutex
	flames map[string]memoryFlame
}

type memoryFlame struct {
	flame    core.Flame
	revision int64
}

func (store *MemoryFlameStore) LoadFlame(_ context.Context, server string) (core.Flame, int64, error) {
	store.mu.Lock()
	defer store.mu.Unlock()
	stored := store.flames[server]
	return stored.flame, stored.revision, nil
}

func (store *MemoryFlameStore) SaveFlame(_ context.Context, server string, revision int64, flame core.Flame) (bool, error) {
	store.mu.Lock()
	defer store.mu.Unlock()
	if store.flames[server].revision != revision {
		return false, nil
	}
	if store.flames == nil {
		store.flames = make(map[string]memoryFlame)
	}
	store.flames[server] = memoryFlame{flame: flame, revision: revision + 1}
	return true, nil
}
