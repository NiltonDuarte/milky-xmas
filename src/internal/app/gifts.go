package app

import (
	"context"
	"fmt"
	"time"

	"github.com/NiltonDuarte/milky-xmas/src/internal/core"
)

type Member struct {
	ServerID string
	UserID   string
}

type GiftStore interface {
	Load(context.Context, Member) (core.GiftRecord, error)
	// Save and SaveTransfer compare the stored records with the observed snapshots.
	// Missing records are zero values. SaveTransfer applies both updates atomically.
	Save(context.Context, GiftUpdate) (bool, error)
	SaveTransfer(context.Context, GiftUpdate, GiftUpdate) (bool, error)
	// LastAuraSend is when a send to the recipient last moved the sender's aura toward good, or
	// toward bad. It is zero when none has. SaveTransfer keeps these from GiftUpdate.AuraSend.
	LastAuraSend(ctx context.Context, sender Member, recipientID string, good bool) (time.Time, error)
}

// AuraSend records that a send moved the sender's aura.
type AuraSend struct {
	RecipientID string
	Good        bool
	At          time.Time
}

type GiftUpdate struct {
	Member   Member
	Previous core.GiftRecord
	Next     core.GiftRecord
	// Reason says what changed the inventory, so stores can keep a history for scoreboards.
	Reason Reason
	// AuraSend, when set, is kept together with a transfer.
	AuraSend *AuraSend
	// Snowman, when set, is kept together with this change, so a build and its price stand or fall together.
	Snowman *core.Snowman
	// SnowmanItems are items found in this change, kept together with it.
	SnowmanItems []core.SnowmanItem
}

// Reason is what changed a player's inventory or aura.
type Reason string

const (
	ReasonDaily         Reason = "daily_claim"
	ReasonDrop          Reason = "drop_claim"
	ReasonSendGift      Reason = "send_gift"
	ReasonSendCoal      Reason = "send_coal"
	ReasonThrowSnowball Reason = "throw_snowball"
	ReasonModGift       Reason = "mod_gift"
	ReasonGrinchReward  Reason = "grinch_reward"
	// ReasonGrinchBackfill pays the 🎁 picks of fights from before they gave gifts.
	ReasonGrinchBackfill Reason = "grinch_backfill"
	ReasonWater          Reason = "water"
	ReasonOpenGift       Reason = "open_gift"
	ReasonBuildSnowman   Reason = "build_snowman"
)

type GiftClaim struct {
	Collected bool
	Rarity    core.GiftRarity
	Amount    int64
	Total     int64
	NextClaim time.Time
	Remaining time.Duration
	// Bonus is what the player's list added. Its gifts are included in Amount.
	Bonus core.DailyBonus
}

func NewService(store Store, now func() time.Time, random func(int) int) Service {
	return Service{gifts: store, advent: store, auras: store, stats: store, snowmen: store, now: now, random: random, tuning: core.DefaultTuning()}
}

func (service Service) ClaimGift(ctx context.Context, member Member) (GiftClaim, error) {
	now := service.now().UTC()
	roll := service.random(core.MaxDailyGifts)
	rarity := service.tuning.Gifts.DailyGiftRarity(service.random(core.GiftRarityRolls))
	neutralRoll := service.random(core.NeutralRolls) // A neutral player's gift or Coal.
	for ctx.Err() == nil {
		record, err := service.gifts.Load(ctx, member)
		if err != nil {
			return GiftClaim{}, fmt.Errorf("load gift total: %w", err)
		}
		updated, next, collected, err := record.Collect(now, service.tuning.Aura.DailyAmountRoll(record.Aura, roll), rarity)
		if err != nil {
			return GiftClaim{}, err
		}
		if !collected {
			return GiftClaim{Total: record.Inventory.GiftTotal(), NextClaim: next, Remaining: next.Sub(now)}, nil
		}
		var bonus core.DailyBonus
		updated, bonus = service.tuning.Aura.AddDailyBonus(updated, rarity, neutralRoll)
		saved, err := service.gifts.Save(ctx, GiftUpdate{Member: member, Previous: record, Next: updated, Reason: ReasonDaily})
		if err != nil {
			return GiftClaim{}, fmt.Errorf("save gift claim: %w", err)
		}
		if saved {
			return GiftClaim{
				Collected: true,
				Rarity:    rarity,
				Amount:    dailyAmount(service.tuning.Aura.DailyAmountRoll(record.Aura, roll), bonus),
				Bonus:     bonus,
				Total:     updated.Inventory.GiftTotal(),
				NextClaim: next,
			}, nil
		}
	}
	return GiftClaim{}, ctx.Err()
}

// dailyAmount is how many gifts a claim added: the rolled amount and the Nice list's extra, or none
// when a neutral claim turned into Coal.
func dailyAmount(roll int, bonus core.DailyBonus) int64 {
	if bonus.CoalInstead {
		return 0
	}
	return int64(roll) + 1 + bonus.Gifts
}
