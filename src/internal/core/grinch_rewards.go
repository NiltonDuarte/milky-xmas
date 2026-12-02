package core

import "math"

type GrinchReward struct {
	Gift            GiftRarity // One gift of this rarity, from a 🎁 pick in the final attack.
	Snowballs       int64
	Coal            int64
	YellowSnowballs int64
	// SpentGift, when set, takes one gift of the rarity, which got the player back up.
	SpentGift GiftRarity
	// UsedShield takes the player's shield, which blocked a hit.
	UsedShield bool
}

// Gifts is how many gifts of the rarity the inventory holds.
func (inventory Inventory) Gifts(rarity GiftRarity) int64 {
	if balance := inventory.balance(rarity); balance != nil {
		return *balance
	}
	return 0
}

func (inventory Inventory) AddGrinchReward(reward GrinchReward) Inventory {
	if balance := inventory.balance(reward.SpentGift); balance != nil && *balance > 0 {
		*balance--
	}
	if reward.UsedShield {
		inventory.Shields = 0
	}
	if balance := inventory.balance(reward.Gift); balance != nil && *balance < math.MaxInt64 {
		*balance++
	}
	inventory.Snowballs += min(reward.Snowballs, math.MaxInt64-inventory.Snowballs)
	inventory.Coal += min(reward.Coal, math.MaxInt64-inventory.Coal)
	inventory.YellowSnowballs += min(reward.YellowSnowballs, math.MaxInt64-inventory.YellowSnowballs)
	return inventory
}

// LossRewards returns the grant of each registered participant on a loss. A player's list can
// change the Coal.
func (g Grinch) LossRewards(rules GrinchRules) map[string]GrinchReward {
	if g.Phase != GrinchDefeat && g.Phase != GrinchEscaped {
		return nil
	}
	rewards := make(map[string]GrinchReward, len(g.Joined))
	for member := range g.Joined {
		rewards[member] = GrinchReward{Coal: g.perks(rules, member).LossCoal, YellowSnowballs: int64(len(g.Joined)) * rules.LossYellowPerGroupMember}
	}
	return rewards
}

// GrinchGiftRarity is the gift a 🎁 pick of the drawn points gives: 1 or 2 points a Normal gift,
// 3 or 4 a Rare gift, and 5 or more an Epic gift.
func GrinchGiftRarity(points int) GiftRarity {
	switch {
	case points >= 5:
		return EpicGift
	case points >= 3:
		return RareGift
	default:
		return NormalGift
	}
}

// GrinchGiftWords names the gift of a 🎁 pick with its article: "a Rare gift", "an Epic gift".
func GrinchGiftWords(points int) string {
	switch GrinchGiftRarity(points) {
	case EpicGift:
		return "an Epic gift"
	case RareGift:
		return "a Rare gift"
	default:
		return "a Normal gift"
	}
}

// UnpaidGrinchGifts is what the fights that kept 🎁 picks only as points owe each player. Only
// each player's total points of a fight were kept, so every 3 points of a fight pay a Rare gift,
// the value of an average pick, and the rest pays Normal gifts.
func UnpaidGrinchGifts(fights []Grinch) map[string]Inventory {
	owed := map[string]Inventory{}
	for _, fight := range fights {
		if fight.GiftsInStocking {
			continue
		}
		for member, points := range fight.Gifts {
			if points <= 0 {
				continue
			}
			gifts := owed[member]
			gifts.Rare += int64(points / 3)
			gifts.Normal += int64(points % 3)
			owed[member] = gifts
		}
	}
	return owed
}
