package app

import (
	"context"
	"fmt"
	"slices"

	"github.com/NiltonDuarte/milky-xmas/src/internal/core"
)

// OpenedGift is what a player found in the gifts they opened.
type OpenedGift struct {
	// Surprises holds one entry for each opened gift.
	Surprises []core.Surprise
	// Quote is set when a surprise is a Christmas quote. Several quote surprises share it.
	Quote core.Quote
}

// OpenGift opens quantity of the member's gifts of the rarity, all or none. Opening does not move
// the aura.
func (service Service) OpenGift(ctx context.Context, member Member, rarity core.GiftRarity, quantity int64) (OpenedGift, error) {
	if member.ServerID == "" || member.UserID == "" {
		return OpenedGift{}, ErrInvalidRecipient
	}
	if quantity < 1 || quantity > core.MaxOpenedGifts {
		return OpenedGift{}, core.ErrOpenQuantity
	}
	rolls := make([]int, quantity)
	for i := range rolls {
		rolls[i] = service.random(4) // 4 fits two and four choices evenly.
	}
	quotes := core.ChristmasQuotes()
	quote := quotes[service.random(len(quotes))]
	for ctx.Err() == nil {
		record, err := service.gifts.Load(ctx, member)
		if err != nil {
			return OpenedGift{}, fmt.Errorf("load inventory: %w", err)
		}
		next, surprises, err := core.OpenGifts(record, rarity, rolls)
		if err != nil {
			return OpenedGift{}, err
		}
		saved, err := service.gifts.Save(ctx, GiftUpdate{Member: member, Previous: record, Next: next, Reason: ReasonOpenGift})
		if err != nil {
			return OpenedGift{}, fmt.Errorf("save opened gifts: %w", err)
		}
		if saved {
			opened := OpenedGift{Surprises: surprises}
			if slices.Contains(surprises, core.SurpriseQuote) {
				opened.Quote = quote
			}
			return opened, nil
		}
	}
	return OpenedGift{}, ctx.Err()
}
