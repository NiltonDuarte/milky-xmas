package core

import (
	"errors"
	"fmt"
)

// SnowmanPart is one thing a player chooses for their snowman.
type SnowmanPart string

const (
	SnowmanEyes    SnowmanPart = "eyes"
	SnowmanNose    SnowmanPart = "nose"
	SnowmanMouth   SnowmanPart = "mouth"
	SnowmanArms    SnowmanPart = "arms"
	SnowmanButtons SnowmanPart = "buttons"
	SnowmanGround  SnowmanPart = "ground"
	SnowmanHat     SnowmanPart = "hat"
)

// SnowmanNone is the choice that leaves a part bare. Every part has it, and a new snowman is all bare.
const SnowmanNone = "none"

// SnowmanParts are the parts in the order the builder lists them.
var SnowmanParts = []SnowmanPart{SnowmanHat, SnowmanEyes, SnowmanNose, SnowmanMouth, SnowmanArms, SnowmanButtons, SnowmanGround}

// SnowmanOption is one thing that can be chosen for a part.
type SnowmanOption struct {
	// ID is what a snowman keeps, so it never changes once a snowman can hold it.
	ID   string
	Name string
	// Only is the list that can wear it. Anyone can use an option that leaves it empty.
	Only AuraList
	// Free options are every player's from the start. The others are found in gifts.
	Free bool
}

// Exclusive says whether only one list can use the option.
func (option SnowmanOption) Exclusive() bool {
	return option.Only != ""
}

// The first option of each part leaves it bare. The free ones come next, then the ones to find.
var snowmanOptions = map[SnowmanPart][]SnowmanOption{
	SnowmanEyes: {
		{ID: SnowmanNone, Name: "No eyes"}, {ID: "coal", Name: "Coal eyes", Free: true}, {ID: "lashes", Name: "Lashes"}, {ID: "evil", Name: "Evil eyes"}, {ID: "scout", Name: "Scout eyes"}, {ID: "fairy", Name: "Fairy eyes"}, {ID: "bunny", Name: "Bunny eyes"},
		{ID: "goat", Name: "Goat eyes"}, {ID: "pigeon", Name: "Pigeon eyes"}, {ID: "hen", Name: "Hen eyes"},
	},
	SnowmanNose: {
		{ID: SnowmanNone, Name: "No nose"}, {ID: "carrot", Name: "Carrot", Free: true}, {ID: "reindeer", Name: "Reindeer nose"}, {ID: "bat", Name: "Bat nose"}, {ID: "fairy", Name: "Fairy nose"}, {ID: "bunny", Name: "Bunny nose"},
		{ID: "cow", Name: "Cow nose"}, {ID: "pigeon", Name: "Pigeon beak"}, {ID: "hen", Name: "Hen beak"},
	},
	SnowmanMouth: {
		{ID: SnowmanNone, Name: "No mouth"}, {ID: "stones", Name: "Stones", Free: true}, {ID: "smile", Name: "Smile"}, {ID: "fangs", Name: "Fangs"}, {ID: "straight", Name: "Straight mouth"}, {ID: "lips", Name: "Red lips"}, {ID: "bunny", Name: "Bunny mouth"},
		{ID: "cow", Name: "Cow mouth"}, {ID: "hen", Name: "Hen wattles"},
	},
	SnowmanArms: {
		{ID: SnowmanNone, Name: "No arms"}, {ID: "branches", Name: "Branches", Free: true}, {ID: "hooves", Name: "Reindeer legs"}, {ID: "wings", Name: "Bat wings"}, {ID: "hands", Name: "Scout hands"}, {ID: "fairy", Name: "Fairy wings"},
	},
	SnowmanButtons: {
		{ID: SnowmanNone, Name: "Bare chest"}, {ID: "coal", Name: "Coal", Free: true}, {ID: "fur", Name: "Deer fur"}, {ID: "abs", Name: "Burning abs"}, {ID: "neckerchief", Name: "Neckerchief"}, {ID: "corset", Name: "Corset"}, {ID: "hijab", Name: "Hijab scarf"},
		{ID: "goat", Name: "Goat beard"}, {ID: "cow", Name: "Cow udder"},
	},
	SnowmanGround: {
		{ID: SnowmanNone, Name: "Bare feet"}, {ID: "snow", Name: "Snow", Free: true}, {ID: "grass", Name: "Grass"}, {ID: "coal", Name: "Burning coal"}, {ID: "boots", Name: "Scout boots"}, {ID: "elf", Name: "Elf boots"}, {ID: "pigeon", Name: "Pigeon branch"},
	},
	SnowmanHat: {
		{ID: SnowmanNone, Name: "No hat"},
		{ID: "santa", Name: "Santa hat"},
		{ID: "antlers", Name: "Antlers"},
		{ID: "devil", Name: "Devil horns"},
		{ID: "scout", Name: "Scout hat"},
		{ID: "fairy", Name: "Fairy antlers"},
		{ID: "bunny", Name: "Bunny ears"},
		{ID: "hijab", Name: "Hijab"},
		{ID: "cow", Name: "Cow ears"},
		{ID: "goat", Name: "Goat horns"},
		{ID: "hen", Name: "Furry hen crest"},
		{ID: "angel", Name: "Angel horns", Only: NiceList},
		{ID: "horns", Name: "Little horns", Only: NaughtyList},
	},
}

// SnowmanOptions lists what can be chosen for a part, in the order shown.
func SnowmanOptions(part SnowmanPart) []SnowmanOption {
	return append([]SnowmanOption(nil), snowmanOptions[part]...)
}

// FindSnowmanOption looks an option up by its ID.
func FindSnowmanOption(part SnowmanPart, id string) (SnowmanOption, bool) {
	for _, option := range snowmanOptions[part] {
		if option.ID == id {
			return option, true
		}
	}
	return SnowmanOption{}, false
}

// Snowman is the choice made for each part.
type Snowman struct {
	Eyes    string
	Nose    string
	Mouth   string
	Arms    string
	Buttons string
	Ground  string
	Hat     string
}

// DefaultSnowman is the snowman the builder starts from: the bare body.
func DefaultSnowman() Snowman {
	var snowman Snowman
	for _, part := range SnowmanParts {
		snowman = snowman.With(part, snowmanOptions[part][0].ID)
	}
	return snowman
}

// Choice is the ID chosen for the part.
func (snowman Snowman) Choice(part SnowmanPart) string {
	switch part {
	case SnowmanEyes:
		return snowman.Eyes
	case SnowmanNose:
		return snowman.Nose
	case SnowmanMouth:
		return snowman.Mouth
	case SnowmanArms:
		return snowman.Arms
	case SnowmanButtons:
		return snowman.Buttons
	case SnowmanGround:
		return snowman.Ground
	case SnowmanHat:
		return snowman.Hat
	}
	return ""
}

// With is the snowman with another choice for one part. The choice is not checked.
func (snowman Snowman) With(part SnowmanPart, id string) Snowman {
	switch part {
	case SnowmanEyes:
		snowman.Eyes = id
	case SnowmanNose:
		snowman.Nose = id
	case SnowmanMouth:
		snowman.Mouth = id
	case SnowmanArms:
		snowman.Arms = id
	case SnowmanButtons:
		snowman.Buttons = id
	case SnowmanGround:
		snowman.Ground = id
	case SnowmanHat:
		snowman.Hat = id
	}
	return snowman
}

var (
	ErrSnowmanOption = errors.New("unknown snowman part or option")
	// ErrSnowmanSnowballs is wrapped by SnowmanPriceError.
	ErrSnowmanSnowballs = errors.New("not enough snowballs to build a snowman")
)

// SnowmanListError says an option is kept for a list the player is not on.
type SnowmanListError struct {
	Part   SnowmanPart
	Option SnowmanOption
}

func (err SnowmanListError) Error() string {
	return fmt.Sprintf("the %s is only for the %s list", err.Option.Name, err.Option.Only)
}

// SnowmanPriceError says how many Snowballs a build needs and how many the player has.
type SnowmanPriceError struct {
	Price, Have int64
}

func (err SnowmanPriceError) Error() string {
	return fmt.Sprintf("a snowman costs %d snowballs and you have %d", err.Price, err.Have)
}

func (err SnowmanPriceError) Unwrap() error { return ErrSnowmanSnowballs }

// Check says whether every part holds a known option that the list can wear and the player has found.
func (snowman Snowman) Check(list AuraList, found SnowmanItems) error {
	for _, part := range SnowmanParts {
		option, ok := FindSnowmanOption(part, snowman.Choice(part))
		if !ok {
			return ErrSnowmanOption
		}
		if option.Exclusive() && option.Only != list {
			return SnowmanListError{Part: part, Option: option}
		}
		if !found.Owns(part, option.ID) {
			return SnowmanLockedError{Part: part, Option: option}
		}
	}
	return nil
}

// Shown is the snowman as everyone sees it: an option kept for a list its owner is no longer on
// is left out, and the bare head or default part is shown in its place.
func (snowman Snowman) Shown(list AuraList) Snowman {
	for _, part := range SnowmanParts {
		option, ok := FindSnowmanOption(part, snowman.Choice(part))
		if ok && (!option.Exclusive() || option.Only == list) {
			continue
		}
		fallback := snowmanOptions[part][0].ID
		snowman = snowman.With(part, fallback)
	}
	return snowman
}

// Kept is what a save stores. A hat left out of view because its owner is off that list stays
// stored while the owner changes other parts, so it comes back with the list.
func (snowman Snowman) Kept(stored Snowman, list AuraList) Snowman {
	option, ok := FindSnowmanOption(SnowmanHat, stored.Hat)
	if ok && option.Exclusive() && option.Only != list && snowman.Hat == SnowmanNone {
		snowman.Hat = stored.Hat
	}
	return snowman
}

// PaySnowman takes the price of a new snowman out of the record.
func PaySnowman(record GiftRecord, price int64) (GiftRecord, error) {
	if record.Inventory.Snowballs < price {
		return record, SnowmanPriceError{Price: price, Have: record.Inventory.Snowballs}
	}
	record.Inventory.Snowballs -= price
	return record, nil
}
