package core

import "fmt"

// SnowmanItem is one option of one part, such as the fairy wings.
type SnowmanItem struct {
	Part   SnowmanPart
	Option string
}

// SnowmanItems are the items a player has found in their gifts.
type SnowmanItems map[SnowmanItem]bool

// SnowmanFindable says whether an option has to be found in a gift. Leaving a part bare and the free
// options are every player's, and the options of one list come from that list, so none of them is found.
func SnowmanFindable(part SnowmanPart, id string) bool {
	option, ok := FindSnowmanOption(part, id)
	return ok && id != SnowmanNone && !option.Free && !option.Exclusive()
}

// FindableSnowmanItems lists every item that has to be found, in the order the builder shows them.
func FindableSnowmanItems() []SnowmanItem {
	var items []SnowmanItem
	for _, part := range SnowmanParts {
		for _, option := range snowmanOptions[part] {
			if SnowmanFindable(part, option.ID) {
				items = append(items, SnowmanItem{Part: part, Option: option.ID})
			}
		}
	}
	return items
}

// AllSnowmanItems is every item that has to be found, as a set.
func AllSnowmanItems() SnowmanItems {
	items := SnowmanItems{}
	for _, item := range FindableSnowmanItems() {
		items[item] = true
	}
	return items
}

// Owns says whether the player may use the option as far as finding it goes. An option that
// is not found in gifts is always theirs to use.
func (items SnowmanItems) Owns(part SnowmanPart, id string) bool {
	return !SnowmanFindable(part, id) || items[SnowmanItem{Part: part, Option: id}]
}

// SnowmanLockedError says an option has not been found yet.
type SnowmanLockedError struct {
	Part   SnowmanPart
	Option SnowmanOption
}

func (err SnowmanLockedError) Error() string {
	return fmt.Sprintf("the %s has not been found in a gift yet", err.Option.Name)
}

// SnowmanDropRoll is the random numbers for one opened gift: Chance in 0..99 against the drop chance,
// and Pick, which chooses among the items not found yet.
type SnowmanDropRoll struct {
	Chance, Pick int
}

// SnowmanDropChances are the chances, in percent, that an opened gift of each rarity holds an item.
type SnowmanDropChances struct {
	Normal, Rare, Epic int
}

// For is the chance, in percent, for the rarity.
func (chances SnowmanDropChances) For(rarity GiftRarity) int {
	switch rarity {
	case NormalGift:
		return chances.Normal
	case RareGift:
		return chances.Rare
	case EpicGift:
		return chances.Epic
	}
	return 0
}

// DropSnowmanItems opens the gifts one after the other. A gift whose roll is under the chance holds
// one item the player has not found yet, so no item drops twice. Nothing drops once all are found.
func DropSnowmanItems(found SnowmanItems, chance int, rolls []SnowmanDropRoll) (SnowmanItems, []SnowmanItem) {
	next := make(SnowmanItems, len(found)+len(rolls))
	for item := range found {
		next[item] = true
	}
	var dropped []SnowmanItem
	for _, roll := range rolls {
		if roll.Chance >= chance {
			continue
		}
		var missing []SnowmanItem
		for _, item := range FindableSnowmanItems() {
			if !next[item] {
				missing = append(missing, item)
			}
		}
		if len(missing) == 0 {
			break
		}
		item := missing[roll.Pick%len(missing)]
		next[item] = true
		dropped = append(dropped, item)
	}
	return next, dropped
}
