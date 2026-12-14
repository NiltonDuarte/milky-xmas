package app

import (
	"context"
	"fmt"

	"github.com/NiltonDuarte/milky-xmas/src/internal/core"
)

// SnowmanStore keeps the snowmen. They are saved with a GiftUpdate, so a build and its price are one change.
type SnowmanStore interface {
	// LoadSnowman is the member's saved snowman, or false when they have none.
	LoadSnowman(context.Context, Member) (core.Snowman, bool, error)
	// LoadSnowmanItems are the items the member found in gifts.
	LoadSnowmanItems(context.Context, Member) (core.SnowmanItems, error)
}

// SnowmanSheet is a player's snowman with what the builder needs around it.
type SnowmanSheet struct {
	// Snowman is as others see it. It starts as the default when the player has none yet.
	Snowman core.Snowman
	// Saved says whether the player has built one.
	Saved bool
	// List is the list the player is on now, which decides the exclusive options they can use.
	List core.AuraList
	// Found is what the player has found in gifts, which decides the options they can use.
	Found core.SnowmanItems
	// Price is what a new snowman costs, and Snowballs is how many the player has.
	Price, Snowballs int64
}

// SnowmanBuilt is the result of saving a snowman.
type SnowmanBuilt struct {
	Snowman core.Snowman
	// First says it was the player's first one, which cost the price.
	First     bool
	Charged   int64
	Snowballs int64
}

// usableItems are the items the player may put on a snowman: the ones they found, or all of them
// when the tuning unlocks everything for testing.
func (service Service) usableItems(ctx context.Context, member Member) (core.SnowmanItems, error) {
	if service.tuning.SnowmanUnlockAll {
		return core.AllSnowmanItems(), nil
	}
	return service.snowmen.LoadSnowmanItems(ctx, member)
}

// ViewSnowman is the snowman of the member, as the others see it.
func (service Service) ViewSnowman(ctx context.Context, member Member) (SnowmanSheet, error) {
	if member.ServerID == "" || member.UserID == "" {
		return SnowmanSheet{}, ErrInvalidRecipient
	}
	record, err := service.gifts.Load(ctx, member)
	if err != nil {
		return SnowmanSheet{}, fmt.Errorf("load player: %w", err)
	}
	stored, saved, err := service.snowmen.LoadSnowman(ctx, member)
	if err != nil {
		return SnowmanSheet{}, fmt.Errorf("load snowman: %w", err)
	}
	found, err := service.usableItems(ctx, member)
	if err != nil {
		return SnowmanSheet{}, fmt.Errorf("load snowman items: %w", err)
	}
	list := service.tuning.Aura.List(record.Aura)
	if !saved {
		stored = core.DefaultSnowman()
	}
	return SnowmanSheet{Snowman: stored.Shown(list), Saved: saved, List: list, Found: found, Price: service.tuning.SnowmanPrice, Snowballs: record.Inventory.Snowballs}, nil
}

// BuildSnowman saves the snowman the player chose. The first one costs the price in normal
// Snowballs; changing it later is free.
func (service Service) BuildSnowman(ctx context.Context, member Member, choice core.Snowman) (SnowmanBuilt, error) {
	if member.ServerID == "" || member.UserID == "" {
		return SnowmanBuilt{}, ErrInvalidRecipient
	}
	for ctx.Err() == nil {
		record, err := service.gifts.Load(ctx, member)
		if err != nil {
			return SnowmanBuilt{}, fmt.Errorf("load player: %w", err)
		}
		stored, saved, err := service.snowmen.LoadSnowman(ctx, member)
		if err != nil {
			return SnowmanBuilt{}, fmt.Errorf("load snowman: %w", err)
		}
		found, err := service.usableItems(ctx, member)
		if err != nil {
			return SnowmanBuilt{}, fmt.Errorf("load snowman items: %w", err)
		}
		list := service.tuning.Aura.List(record.Aura)
		if err := choice.Check(list, found); err != nil {
			return SnowmanBuilt{}, err
		}
		next, charged := record, int64(0)
		if !saved {
			if next, err = core.PaySnowman(record, service.tuning.SnowmanPrice); err != nil {
				return SnowmanBuilt{}, err
			}
			charged = service.tuning.SnowmanPrice
		} else {
			choice = choice.Kept(stored, list)
		}
		update := GiftUpdate{Member: member, Previous: record, Next: next, Snowman: &choice}
		if charged > 0 {
			update.Reason = ReasonBuildSnowman
		}
		ok, err := service.gifts.Save(ctx, update)
		if err != nil {
			return SnowmanBuilt{}, fmt.Errorf("save snowman: %w", err)
		}
		if ok {
			return SnowmanBuilt{Snowman: choice.Shown(list), First: !saved, Charged: charged, Snowballs: next.Inventory.Snowballs}, nil
		}
	}
	return SnowmanBuilt{}, ctx.Err()
}
