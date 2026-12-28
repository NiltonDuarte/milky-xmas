package core

import (
	"cmp"
	"errors"
	"maps"
	"slices"
	"time"
)

// FlameMaxLevel is the highest level of the demon's flame, in percent. It is structural and not
// tunable.
const FlameMaxLevel = 100

// The default numbers of the flame, documented in the README.
const (
	FlameStartLevel    = 50
	FlameCoalPoints    = 5
	FlameDecayPoints   = 2
	FlameDecayInterval = time.Hour
)

// FlameRules holds the adjustable numbers of the demon's flame.
type FlameRules struct {
	// StartLevel is the level, in percent, of a flame nobody has touched yet.
	StartLevel int
	// CoalPoints is the percent one piece of Coal adds.
	CoalPoints int
	// DecayPoints is the percent the flame loses every DecayInterval. Zero keeps it from falling.
	DecayPoints   int
	DecayInterval time.Duration
	// EventEnd is when the flame stops falling and cannot be fed any more.
	EventEnd time.Time
}

// DefaultFlameRules returns the numbers the flame uses without a tuning file. It ends with the tree.
func DefaultFlameRules() FlameRules {
	return FlameRules{
		StartLevel: FlameStartLevel, CoalPoints: FlameCoalPoints, DecayPoints: FlameDecayPoints,
		DecayInterval: FlameDecayInterval, EventEnd: TreeEventEnd,
	}
}

// FlameStage is how the flame is doing. The text and the picture of the festival both follow it.
type FlameStage int

const (
	FlameOut     FlameStage = iota // 0%
	FlameLow                       // under 25%
	FlameSteady                    // 25% to 74%
	FlameRoaring                   // 75% to 99%
	FlameFull                      // 100%
)

// FlameStages lists every stage, from out to full.
var FlameStages = []FlameStage{FlameOut, FlameLow, FlameSteady, FlameRoaring, FlameFull}

// FlameStageAt is the stage of a flame at level percent.
func FlameStageAt(level int) FlameStage {
	switch {
	case level <= 0:
		return FlameOut
	case level < 25:
		return FlameLow
	case level < 75:
		return FlameSteady
	case level < FlameMaxLevel:
		return FlameRoaring
	default:
		return FlameFull
	}
}

// EventOver reports whether the event has ended.
func (rules FlameRules) EventOver(now time.Time) bool { return !now.Before(rules.EventEnd) }

// PiecesToFill is how many pieces of Coal take a flame at level to the top. The last piece may
// be worth less than CoalPoints.
func (rules FlameRules) PiecesToFill(level int) int {
	missing := FlameMaxLevel - level
	if missing <= 0 {
		return 0
	}
	return (missing + rules.CoalPoints - 1) / rules.CoalPoints
}

var (
	ErrFlameFull      = errors.New("the flame cannot burn higher")
	ErrFlameEventOver = errors.New("the event is over")
	ErrBurnQuantity   = errors.New("the quantity is out of range")
)

// Flame is the server's demon flame. The zero value is a flame nobody has touched yet.
type Flame struct {
	Level int
	// Since is when the current decay interval began.
	Since time.Time
	// Burned is the Coal each player has thrown into the flame.
	Burned map[string]int64 `json:",omitempty"`
}

// At returns the flame as it stands at now, after any decay.
func (f Flame) At(rules FlameRules, now time.Time) Flame {
	if rules.EventOver(now) {
		now = rules.EventEnd // The flame keeps the level it had when the event ended.
	}
	if f.Since.IsZero() {
		f.Level, f.Since = rules.StartLevel, now
		return f
	}
	if intervals := int(now.Sub(f.Since) / rules.DecayInterval); intervals > 0 {
		f.Level = max(0, f.Level-intervals*rules.DecayPoints)
		f.Since = f.Since.Add(time.Duration(intervals) * rules.DecayInterval)
		if f.Level == 0 {
			f.Since = now // A flame that is out does not owe time for the hours it was out.
		}
	}
	return f
}

// Burn throws up to quantity pieces of Coal, as many as fit, into the flame for the member and
// returns the next flame and the pieces used. It does not change the receiver's map.
func (f Flame) Burn(rules FlameRules, now time.Time, member string, quantity int) (Flame, int, error) {
	next := f.At(rules, now)
	if quantity < 1 {
		return next, 0, ErrBurnQuantity
	}
	if rules.EventOver(now) {
		return next, 0, ErrFlameEventOver
	}
	used := min(quantity, rules.PiecesToFill(next.Level))
	if used == 0 {
		return next, 0, ErrFlameFull
	}
	next.Level = min(FlameMaxLevel, next.Level+used*rules.CoalPoints)
	next.Burned = maps.Clone(f.Burned)
	if next.Burned == nil {
		next.Burned = make(map[string]int64)
	}
	next.Burned[member] += int64(used)
	return next, used, nil
}

// FlameBurner is a player and the Coal they have thrown into the flame.
type FlameBurner struct {
	Member string
	Coal   int64
}

// TopBurners lists the n players who threw the most Coal, the most first. Ties go by player ID.
func (f Flame) TopBurners(n int) []FlameBurner {
	burners := make([]FlameBurner, 0, len(f.Burned))
	for member, coal := range f.Burned {
		if coal > 0 {
			burners = append(burners, FlameBurner{Member: member, Coal: coal})
		}
	}
	slices.SortFunc(burners, func(a, b FlameBurner) int {
		return cmp.Or(cmp.Compare(b.Coal, a.Coal), cmp.Compare(a.Member, b.Member))
	})
	return burners[:min(n, len(burners))]
}
