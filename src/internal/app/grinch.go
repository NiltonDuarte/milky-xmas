package app

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/NiltonDuarte/milky-xmas/src/internal/core"
)

type GrinchStore interface {
	LoadGrinch(context.Context, string) (core.Grinch, int64, error)
	// SaveGrinch commits the new encounter revision and its inventory grants together.
	SaveGrinch(context.Context, string, int64, core.Grinch, string, map[string]core.GrinchReward) (bool, error)
}

// NeedGift is the reply to a revival without a gift of the chosen rarity.
const NeedGift = "You don't have a gift of that rarity."

// GrinchAnnouncement says where an announced fight is shown and when it began.
type GrinchAnnouncement struct {
	MessageID string // The message players press buttons on.
	PictureID string // The picture's own message, when the display keeps it apart.
	At        time.Time
}

type GrinchDisplay interface {
	Announce(context.Context, core.Grinch) (GrinchAnnouncement, error)
	Update(context.Context, core.Grinch) error
}

type GrinchEncounter struct {
	store     GrinchStore
	scope     string
	server    string
	rules     core.GrinchRules
	now       func() time.Time
	random    func(int) int
	displayMu sync.Mutex
	// players, when set, holds the aura that gives players their list's perks.
	players GiftStore
	aura    core.AuraRules
}

// AuraEncounter makes the encounter apply the perks of the players this service stores.
func (service Service) AuraEncounter(encounter *GrinchEncounter) *GrinchEncounter {
	encounter.players, encounter.aura = service.gifts, service.tuning.Aura
	return encounter
}

func NewGrinchEncounter(store GrinchStore, server, scope string, rules core.GrinchRules, now func() time.Time, random func(int) int) *GrinchEncounter {
	return &GrinchEncounter{store: store, server: server, scope: scope, rules: rules, now: now, random: random}
}

// Rules returns the fight numbers this encounter applies, for adapters that render them.
func (e *GrinchEncounter) Rules() core.GrinchRules {
	return e.rules
}

func (e *GrinchEncounter) change(ctx context.Context, update func(*core.Grinch) bool) (core.Grinch, bool, error) {
	return e.changeWithRewards(ctx, func(state *core.Grinch) (bool, map[string]core.GrinchReward) {
		return update(state), nil
	})
}

func (e *GrinchEncounter) changeWithRewards(ctx context.Context, update func(*core.Grinch) (bool, map[string]core.GrinchReward)) (core.Grinch, bool, error) {
	for ctx.Err() == nil {
		state, version, err := e.store.LoadGrinch(ctx, e.scope)
		if err != nil {
			return core.Grinch{}, false, err
		}
		wasActive := state.EndedAt.IsZero()
		changed, rewards := update(&state)
		if !changed {
			return state, false, nil
		}
		if wasActive && !state.EndedAt.IsZero() {
			rewards = state.LossRewards(e.rules)
		}
		saved, err := e.store.SaveGrinch(ctx, e.scope, version, state, e.server, rewards)
		if err != nil || saved {
			return state, saved, err
		}
	}
	return core.Grinch{}, false, ctx.Err()
}

func (e *GrinchEncounter) Spawn(ctx context.Context, activity time.Time, manual bool, display GrinchDisplay) (bool, error) {
	now := e.now()
	roll := e.random(100)
	e.displayMu.Lock()
	defer e.displayMu.Unlock()
	state, reserved, err := e.change(ctx, func(g *core.Grinch) bool {
		g.Advance(e.rules, now)
		// Keep an ended announcement until its final state has been shown.
		if (g.Dirty && g.MessageID != "") || !g.CanSpawn(e.rules, now, activity, roll, manual) {
			return false
		}
		*g = core.Grinch{ID: fmt.Sprint(now.UnixNano()), Phase: core.GrinchPending, StartedAt: now, HP: core.GrinchBossHP, GiftsInStocking: true}
		return true
	})
	if err != nil || !reserved {
		return false, err
	}
	announced, err := display.Announce(ctx, state)
	if err != nil {
		return false, err // Retain the reservation during an uncertain send.
	}
	// Sending the announcement may outlast the caller's time, and the sent message must be saved.
	save, cancel := context.WithTimeout(context.WithoutCancel(ctx), 3*time.Second)
	defer cancel()
	_, saved, err := e.change(save, func(g *core.Grinch) bool {
		if g.ID != state.ID || g.Phase != core.GrinchPending {
			return false
		}
		g.MessageID, g.PictureID, g.StartedAt, g.Phase = announced.MessageID, announced.PictureID, announced.At, core.GrinchLobby
		g.Joined = make(map[string]bool)
		g.PlayerDamage = make(map[string]int)
		g.DamageDealt = make(map[string]core.GrinchDamage)
		g.Accepted = make(map[string]bool)
		g.Dirty = true
		return true
	})
	return saved, err
}

func (e *GrinchEncounter) Play(ctx context.Context, id, message string, move core.GrinchMove) (core.Grinch, string, error) {
	var reply string
	next := uint8(e.random(254) + 1) // Both emoji types appear.
	move.Roll = e.random(1_000_000)  // Picks the Grinch's line.
	move.CounterRoll = e.random(100)
	if move.Phase == core.GrinchAttack || move.Phase == core.GrinchFinalAttack {
		move.FinalBoard = uint8(e.random(14) + 1) // Both attack and gift tiles.
		move.SnowballLeft = 1 + e.random(core.GrinchSnowballSlot)
	}
	if move.Phase == core.GrinchFinalAttack {
		move.GiftPoints = e.random(e.rules.GiftPointsMax-e.rules.GiftPointsMin+1) + e.rules.GiftPointsMin
	}
	if e.players != nil {
		record, err := e.players.Load(ctx, Member{ServerID: e.server, UserID: move.Member})
		if err != nil {
			return core.Grinch{}, "", fmt.Errorf("load aura: %w", err)
		}
		move.Perks = e.aura.GrinchPerks(record.Aura, e.rules)
		move.Shield = record.Inventory.Shields > 0
	}
	if move.Revive != "" {
		// Without an inventory to take the gift from, nobody gets back up.
		var record core.GiftRecord
		if e.players != nil {
			var err error
			if record, err = e.players.Load(ctx, Member{ServerID: e.server, UserID: move.Member}); err != nil {
				return core.Grinch{}, "", fmt.Errorf("load gifts: %w", err)
			}
		}
		if record.Inventory.Gifts(move.Revive) < 1 {
			state, _, err := e.store.LoadGrinch(ctx, e.scope)
			return state, NeedGift, err
		}
	}
	shift := move.SnowballLeft
	state, _, err := e.changeWithRewards(ctx, func(g *core.Grinch) (bool, map[string]core.GrinchReward) {
		if g.ID != id || g.MessageID == "" || g.MessageID != message {
			reply = "This fight is no longer active."
			return false, nil
		}
		advanced := g.Advance(e.rules, move.At)
		if advanced && move.Phase != core.GrinchLobby {
			reply = "This part of the fight has ended."
			return true, nil
		}
		move.NextBoard = next
		// The Snowball button always lands somewhere else.
		if shift != 0 {
			move.SnowballLeft = (g.SnowballLeft + shift) % (core.GrinchSnowballSlot + 1)
		}
		if move.FinalBoard != 0 && move.FinalBoard == g.FinalBoard {
			move.FinalBoard = g.FinalBoard%14 + 1 // The row always looks different after a pick.
		}
		count, blocked, snowball, gifts := len(g.Accepted), g.Blocked[move.Member], g.SnowballSlot(), g.Gifts[move.Member]
		reply = g.Move(e.rules, move)
		accepted := len(g.Accepted) != count
		if accepted && g.Blocked[move.Member] > blocked {
			return true, map[string]core.GrinchReward{move.Member: {UsedShield: true}}
		}
		if accepted && move.Revive != "" {
			return true, map[string]core.GrinchReward{move.Member: {SpentGift: move.Revive}}
		}
		if won := g.Gifts[move.Member] - gifts; accepted && won > 0 {
			return true, map[string]core.GrinchReward{move.Member: {Gift: core.GrinchGiftRarity(won)}}
		}
		if accepted && move.Phase == core.GrinchFinalAttack && move.Slot == snowball {
			return true, map[string]core.GrinchReward{move.Member: {Snowballs: e.rules.FinalSnowballReward}}
		}
		return advanced || accepted, nil
	})
	return state, reply, err
}

func (e *GrinchEncounter) RefreshBoard(ctx context.Context, display GrinchDisplay) (core.Grinch, error) {
	return e.sync(ctx, display, true)
}

func (e *GrinchEncounter) Sync(ctx context.Context, display GrinchDisplay) (core.Grinch, error) {
	return e.sync(ctx, display, false)
}

func (e *GrinchEncounter) sync(ctx context.Context, display GrinchDisplay, refreshActive bool) (core.Grinch, error) {
	e.displayMu.Lock()
	defer e.displayMu.Unlock()
	state, _, err := e.change(ctx, func(g *core.Grinch) bool { return g.Advance(e.rules, e.now()) })
	if err != nil || state.MessageID == "" || (!state.Dirty && (!refreshActive || !state.EndedAt.IsZero())) {
		return state, err
	}
	if err := display.Update(ctx, state); err != nil {
		return state, err
	}
	if !state.Dirty {
		return state, nil
	}
	_, _, err = e.change(ctx, func(g *core.Grinch) bool {
		if g.ID != state.ID || g.Phase != state.Phase || len(g.Accepted) != len(state.Accepted) {
			return false
		}
		g.Dirty = false
		return true
	})
	return state, err
}
