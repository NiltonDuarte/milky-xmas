package core

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
)

// GrinchBossHP is the Grinch's full health in hundredths of HP (100%). It is
// structural and not tunable: every other HP number is a share of it.
const GrinchBossHP = 10000

// DefaultSnowmanPrice is the Snowballs a new snowman costs.
const DefaultSnowmanPrice = 15

// The chances, in percent, that an opened gift holds a snowman item.
const (
	DefaultSnowmanDropNormal = 10
	DefaultSnowmanDropRare   = 30
	DefaultSnowmanDropEpic   = 100
)

// RarityOdds are the chances, in percent, of each gift rarity. They add up to 100.
type RarityOdds struct {
	Normal int
	Rare   int
	Epic   int
}

// Roll picks a rarity from a uniform roll in [0, GiftRarityRolls).
func (odds RarityOdds) Roll(roll int) GiftRarity {
	switch {
	case roll < odds.Normal:
		return NormalGift
	case roll < odds.Normal+odds.Rare:
		return RareGift
	default:
		return EpicGift
	}
}

// GiftTuning holds the rarity odds shared by the daily claim and the drops.
type GiftTuning struct {
	DailyRarity RarityOdds
	// BoostedRarity applies to a Random Active Drop of a player on the Nice list.
	BoostedRarity RarityOdds
}

// DailyGiftRarity takes a uniform roll in [0, GiftRarityRolls).
func (tuning GiftTuning) DailyGiftRarity(roll int) GiftRarity {
	return tuning.DailyRarity.Roll(roll)
}

// ActiveDropRarity takes a uniform roll in [0, GiftRarityRolls). Players on the Nice list have a
// better chance of rare and epic gifts.
func (tuning GiftTuning) ActiveDropRarity(roll int, nice bool) GiftRarity {
	if !nice {
		return tuning.DailyRarity.Roll(roll)
	}
	return tuning.BoostedRarity.Roll(roll)
}

// GiftRainTuning holds the numbers of a Gift Rain.
type GiftRainTuning struct {
	// MinMessages and MaxMessages bound, inclusively, the channel messages before a rain.
	MinMessages int
	MaxMessages int
	// ClaimsToEnd is how many collections end a rain.
	ClaimsToEnd int
	// ClaimCooldown is how long a player waits between rain collections.
	ClaimCooldown time.Duration
	// CoalPercent is the chance that a collection gives Coal.
	CoalPercent int
}

// RandomEventsOpen says whether the random events (the Grinch appearing by itself, the activity
// drops and the Christmas quotes) still happen at now. They stop at end; a zero end never stops them.
func RandomEventsOpen(end, now time.Time) bool {
	return end.IsZero() || now.Before(end)
}

// DropTuning holds the numbers shared by both activity drops.
type DropTuning struct {
	// RandomEventsEnd is when drops stop appearing. Drops already open can still be collected.
	RandomEventsEnd time.Time
	Lifetime        time.Duration
	// RandomActiveOneIn makes a Random Active Drop appear on one message in this many.
	RandomActiveOneIn int
	// RandomActiveMinInterval is the shortest time between two Random Active Drops in a channel.
	RandomActiveMinInterval time.Duration
	GiftRain                GiftRainTuning
}

// RandomActiveDropEligible reports whether a qualifying activity message starts a random
// drop. The roll is uniform in [0, RandomActiveOneIn).
func (tuning DropTuning) RandomActiveDropEligible(roll int) bool {
	return roll == 0
}

// GiftRainMessageRange is the number of distinct thresholds a rain can draw.
func (tuning DropTuning) GiftRainMessageRange() int {
	return tuning.GiftRain.MaxMessages - tuning.GiftRain.MinMessages + 1
}

// NextGiftRainThreshold converts a uniform roll in [0, GiftRainMessageRange) to the
// inclusive activity range of a Gift Rain.
func (tuning DropTuning) NextGiftRainThreshold(roll int) int {
	return tuning.GiftRain.MinMessages + roll
}

// RainPrizeIsCoal takes a uniform roll in [0, GiftRarityRolls).
func (tuning DropTuning) RainPrizeIsCoal(roll int) bool {
	return roll < tuning.GiftRain.CoalPercent
}

// GrinchRules holds the numbers of the Grinch fight. HP and damage are in hundredths of
// HP, so 7500 is 75% of the boss.
type GrinchRules struct {
	// RandomEventsEnd is when the Grinch stops appearing by itself. A manual spawn still works and a
	// running fight finishes.
	RandomEventsEnd time.Time
	// SpawnCheckInterval is how often the bot rolls for an automatic appearance.
	SpawnCheckInterval time.Duration
	SpawnChancePercent int
	// ActivityWindow is how recently someone must have spoken in the channel.
	ActivityWindow     time.Duration
	CooldownAfterFight time.Duration

	// StartWindow is how long the announcement waits for the first Start press before the fight is
	// cancelled. RegistrationDuration is the countdown that begins at that press.
	StartWindow          time.Duration
	RegistrationDuration time.Duration
	EarlyStartPlayers    int
	// FightDuration is the combat clock that starts when the boss reaches SnowballsBossHP.
	FightDuration time.Duration

	// SnowballsBossHP, DefenseBossHP, and AttackBossHP are the boss HP at the end of each
	// phase. The final attack ends at zero.
	// SnowballsDuration is how long the group has to reach SnowballsBossHP. If it runs out the Grinch wins.
	SnowballsDuration time.Duration
	SnowballDamage    int
	SnowballsBossHP   int
	DefenseBossHP     int
	// DefenseMissHPLoss is the share, in percent, of a player's maximum HP that a miss costs.
	DefenseMissHPLoss int
	// The group needs DefensePerPlayer safe defenses for each player in the fight, never under
	// DefenseMinimum nor over DefenseMaxDefenses. With the first two at zero it needs one each.
	DefensePerPlayer   int
	DefenseMinimum     int
	DefenseMaxDefenses int
	AttackDamage       int
	// AttackHeavyDamage is what a 🧊 takes when AttackDamage applies as it is. Otherwise only its
	// ratio to AttackDamage counts.
	AttackHeavyDamage int
	AttackBossHP      int

	FinalHitDamage int
	// FinalHitScore is the score points a final hit awards, regardless of the HP it removes. The
	// points are kept for each player and no leaderboard shows them yet.
	FinalHitScore int
	// GiftPointsMin and GiftPointsMax are the range of points a 🎁 pick draws. The points pick the
	// gift it puts in the stocking (GrinchGiftRarity) and count on the gift leaderboard.
	GiftPointsMin       int
	GiftPointsMax       int
	FinalSnowballReward int64

	// HitsPerPlayer and MinHits set how many hits clear the snowball, attack, and final phases:
	// HitsPerPlayer for each player in the fight, and never under MinHits. With both at zero the
	// damage numbers above apply as they are.
	HitsPerPlayer int
	MinHits       int
	// ClickCooldown is how long a player waits between two actions of a fight.
	ClickCooldown time.Duration
	// CounterattackPercent is the chance that the Grinch hits back at an attacker, costing as much
	// HP as a missed defense.
	CounterattackPercent int
	// A fallen player gets back up by spending one of their own gifts, with the HP, in percent,
	// of its rarity. Zero means that rarity cannot bring anyone back.
	ReviveNormalHP int
	ReviveRareHP   int
	ReviveEpicHP   int
	// LastChance is how long the Grinch waits, with nobody left standing, for somebody to get
	// back up.
	LastChance time.Duration

	LossCoal int64
	// LossYellowPerGroupMember multiplies the number of registered players.
	LossYellowPerGroupMember int64
}

// DefensesNeeded is how many safe defenses a group of the given size needs.
func (rules GrinchRules) DefensesNeeded(players int) int {
	needed := max(rules.DefenseMinimum, rules.DefensePerPlayer*players)
	if needed <= 0 {
		needed = players
	}
	return min(needed, rules.DefenseMaxDefenses)
}

// DefenseTotal is the HP the defense phase removes in total, split across the players.
func (rules GrinchRules) DefenseTotal() int {
	return rules.SnowballsBossHP - rules.DefenseBossHP
}

// Tuning is every number that can be adjusted without changing the code.
type Tuning struct {
	Gifts  GiftTuning
	Drops  DropTuning
	Grinch GrinchRules
	Tree   TreeRules
	Flame  FlameRules
	Quotes QuoteRules
	Aura   AuraRules
	// SnowmanPrice is how many normal Snowballs building a snowman costs. Changing one is free.
	SnowmanPrice int64
	// SnowmanDrops are the chances, in percent, that an opened gift holds a snowman item.
	SnowmanDrops SnowmanDropChances
	// SnowmanUnlockAll lets every player use every snowman item, found or not. It is for testing.
	SnowmanUnlockAll bool
}

// The default numbers, documented in docs/activity-drops-numbers.md and
// docs/grinch-fight-numbers.md.
const (
	GiftDropSlots           = 8
	RandomActiveDropRolls   = 50
	GiftRainMinimumMessages = 5
	GiftRainMessageRange    = 96
	GiftRainClaimLimit      = 10
	RainCoalPercent         = 25
	GiftDropLifetime        = 10 * time.Minute
	RandomActiveInterval    = 15 * time.Minute
	GiftRainClaimCooldown   = time.Minute

	GrinchJoinDuration = time.Minute
	GrinchDuration     = 3 * time.Minute
)

// DefaultTuning returns the numbers the bot uses without a tuning file.
func DefaultTuning() Tuning {
	return Tuning{
		Gifts: GiftTuning{
			DailyRarity:   RarityOdds{Normal: 70, Rare: 25, Epic: 5},
			BoostedRarity: RarityOdds{Normal: 50, Rare: 35, Epic: 15},
		},
		Drops: DropTuning{
			Lifetime:                GiftDropLifetime,
			RandomActiveOneIn:       RandomActiveDropRolls,
			RandomActiveMinInterval: RandomActiveInterval,
			GiftRain: GiftRainTuning{
				MinMessages:   GiftRainMinimumMessages,
				MaxMessages:   GiftRainMinimumMessages + GiftRainMessageRange - 1,
				ClaimsToEnd:   GiftRainClaimLimit,
				ClaimCooldown: GiftRainClaimCooldown,
				CoalPercent:   RainCoalPercent,
			},
		},
		Grinch: GrinchRules{
			SpawnCheckInterval:       time.Minute,
			SpawnChancePercent:       10,
			ActivityWindow:           10 * time.Minute,
			CooldownAfterFight:       30 * time.Minute,
			StartWindow:              GrinchJoinDuration,
			RegistrationDuration:     GrinchJoinDuration,
			EarlyStartPlayers:        3,
			FightDuration:            GrinchDuration,
			HitsPerPlayer:            8,
			MinHits:                  15,
			ClickCooldown:            0,
			CounterattackPercent:     10,
			ReviveNormalHP:           25,
			ReviveRareHP:             50,
			ReviveEpicHP:             100,
			LastChance:               20 * time.Second,
			SnowballsDuration:        2 * time.Minute,
			SnowballDamage:           417,
			SnowballsBossHP:          7500,
			DefenseBossHP:            4500,
			DefenseMissHPLoss:        20,
			DefensePerPlayer:         4,
			DefenseMinimum:           8,
			DefenseMaxDefenses:       30,
			AttackDamage:             667,
			AttackHeavyDamage:        801,
			AttackBossHP:             500,
			FinalHitDamage:           84,
			FinalHitScore:            200,
			GiftPointsMin:            1,
			GiftPointsMax:            5,
			FinalSnowballReward:      1,
			LossCoal:                 1,
			LossYellowPerGroupMember: 1,
		},
		Tree:         DefaultTreeRules(),
		Flame:        DefaultFlameRules(),
		Quotes:       DefaultQuoteRules(),
		SnowmanPrice: DefaultSnowmanPrice,
		SnowmanDrops: SnowmanDropChances{Normal: DefaultSnowmanDropNormal, Rare: DefaultSnowmanDropRare, Epic: DefaultSnowmanDropEpic},
		Aura:         DefaultAuraRules(),
	}
}

// Validate reports every number outside its allowed range. Each message starts with the
// key path of the tuning file so the error can be fixed without reading the code.
func (tuning Tuning) Validate() error {
	var problems []error
	bad := func(path, format string, args ...any) {
		problems = append(problems, fmt.Errorf("%s: %s", path, fmt.Sprintf(format, args...)))
	}
	odds := func(path string, o RarityOdds) {
		for _, chance := range []struct {
			name  string
			value int
		}{{"normal", o.Normal}, {"rare", o.Rare}, {"epic", o.Epic}} {
			if chance.value < 0 || chance.value > 100 {
				bad(path+"."+chance.name, "must be between 0 and 100, got %d", chance.value)
			}
		}
		if sum := o.Normal + o.Rare + o.Epic; sum != 100 {
			bad(path, "odds must add up to 100, got %d", sum)
		}
	}
	percent := func(path string, value int) {
		if value < 0 || value > 100 {
			bad(path, "must be between 0 and 100, got %d", value)
		}
	}
	positive := func(path string, d time.Duration) {
		if d <= 0 {
			bad(path, "must be longer than zero, got %s", d)
		}
	}
	atLeastZero := func(path string, d time.Duration) {
		if d < 0 {
			bad(path, "must not be negative, got %s", d)
		}
	}
	atLeast := func(path string, value, minimum int) {
		if value < minimum {
			bad(path, "must be at least %d, got %d", minimum, value)
		}
	}

	gifts := tuning.Gifts
	odds("gifts.daily_rarity", gifts.DailyRarity)
	odds("gifts.good_deeds_boost.rarity", gifts.BoostedRarity)

	drops := tuning.Drops
	positive("drops.lifetime", drops.Lifetime)
	atLeast("drops.random_active.one_in", drops.RandomActiveOneIn, 1)
	atLeastZero("drops.random_active.min_interval", drops.RandomActiveMinInterval)
	rain := drops.GiftRain
	atLeast("drops.gift_rain.min_messages", rain.MinMessages, 1)
	if rain.MaxMessages < rain.MinMessages {
		bad("drops.gift_rain.max_messages", "must be at least min_messages (%d), got %d", rain.MinMessages, rain.MaxMessages)
	}
	atLeast("drops.gift_rain.claims_to_end", rain.ClaimsToEnd, 1)
	atLeastZero("drops.gift_rain.claim_cooldown", rain.ClaimCooldown)
	percent("drops.gift_rain.coal_percent", rain.CoalPercent)

	g := tuning.Grinch
	positive("grinch.spawn.check_interval", g.SpawnCheckInterval)
	percent("grinch.spawn.chance_percent", g.SpawnChancePercent)
	atLeastZero("grinch.spawn.activity_window", g.ActivityWindow)
	atLeastZero("grinch.spawn.cooldown_after_fight", g.CooldownAfterFight)
	positive("grinch.registration.start_window", g.StartWindow)
	positive("grinch.registration.duration", g.RegistrationDuration)
	atLeast("grinch.registration.early_start_players", g.EarlyStartPlayers, 1)
	positive("grinch.fight_duration", g.FightDuration)
	positive("grinch.snowballs.duration", g.SnowballsDuration)

	hundredths := func(path string, value int) {
		if value <= 0 {
			bad(path, "must be above zero, got %s", FormatHundredths(value))
		}
	}
	hundredths("grinch.snowballs.damage", g.SnowballDamage)
	hundredths("grinch.attack.damage", g.AttackDamage)
	hundredths("grinch.attack.heavy_damage", g.AttackHeavyDamage)
	hundredths("grinch.final_attack.hit_damage", g.FinalHitDamage)
	hundredths("grinch.final_attack.hit_score", g.FinalHitScore)
	if g.AttackBossHP <= 0 || g.AttackBossHP >= g.DefenseBossHP || g.DefenseBossHP >= g.SnowballsBossHP || g.SnowballsBossHP >= GrinchBossHP {
		bad("grinch", "boss HP milestones must fall from 100 toward 0 (0 < attack.boss_hp_after < defense.boss_hp_after < snowballs.boss_hp_after < 100), got attack %s, defense %s, snowballs %s",
			FormatHundredths(g.AttackBossHP), FormatHundredths(g.DefenseBossHP), FormatHundredths(g.SnowballsBossHP))
	}
	if g.DefenseMissHPLoss < 1 || g.DefenseMissHPLoss > 100 {
		bad("grinch.defense.miss_hp_loss_percent", "must be between 1 and 100, got %d", g.DefenseMissHPLoss)
	}
	atLeast("grinch.defense.per_player", g.DefensePerPlayer, 0)
	atLeast("grinch.defense.minimum", g.DefenseMinimum, 0)
	atLeast("grinch.defense.max_defenses", g.DefenseMaxDefenses, 1)
	atLeast("grinch.hits.per_player", g.HitsPerPlayer, 0)
	atLeast("grinch.hits.minimum", g.MinHits, 0)
	atLeastZero("grinch.click_cooldown", g.ClickCooldown)
	percent("grinch.counterattack_percent", g.CounterattackPercent)
	percent("grinch.revive.normal_hp_percent", g.ReviveNormalHP)
	percent("grinch.revive.rare_hp_percent", g.ReviveRareHP)
	percent("grinch.revive.epic_hp_percent", g.ReviveEpicHP)
	atLeastZero("grinch.revive.last_chance", g.LastChance)
	atLeast("grinch.final_attack.gift_points.min", g.GiftPointsMin, 1)
	if g.GiftPointsMax < g.GiftPointsMin {
		bad("grinch.final_attack.gift_points.max", "must be at least min (%d), got %d", g.GiftPointsMin, g.GiftPointsMax)
	}
	for _, reward := range []struct {
		path  string
		value int64
	}{
		{"grinch.final_attack.snowballs_reward", g.FinalSnowballReward},
		{"grinch.loss_rewards.coal", g.LossCoal},
		{"grinch.loss_rewards.yellow_snowballs_per_group_member", g.LossYellowPerGroupMember},
	} {
		if reward.value < 0 {
			bad(reward.path, "must not be negative, got %d", reward.value)
		}
	}

	tree := tuning.Tree
	if tree.StartLevel < 0 || tree.StartLevel > TreeMaxLevel {
		bad("tree.start_level", "must be between 0 and %d, got %d", TreeMaxLevel, tree.StartLevel)
	}
	if tree.WaterPoints < 1 || tree.WaterPoints > TreeMaxLevel {
		bad("tree.water_points", "must be between 1 and %d, got %d", TreeMaxLevel, tree.WaterPoints)
	}
	if tree.WaterAura < 0 || tree.WaterAura > int(AuraMax) {
		bad("tree.water_aura", "must be between 0 and %d, got %d", AuraMax, tree.WaterAura)
	}
	positive("tree.decay_interval", tree.DecayInterval)
	if tree.DecayPercent < 0 || tree.DecayPercent > 100 {
		bad("tree.decay_percent", "must be between 0 and 100, got %d", tree.DecayPercent)
	}
	atLeastZero("tree.water_cooldown", tree.WaterCooldown)
	if tree.EventEnd.IsZero() {
		bad("tree.event_end", "must be a date and time")
	}

	flame := tuning.Flame
	if flame.StartLevel < 0 || flame.StartLevel > FlameMaxLevel {
		bad("demon.start_level", "must be between 0 and %d, got %d", FlameMaxLevel, flame.StartLevel)
	}
	if flame.CoalPoints < 1 || flame.CoalPoints > FlameMaxLevel {
		bad("demon.coal_points", "must be between 1 and %d, got %d", FlameMaxLevel, flame.CoalPoints)
	}
	if flame.DecayPoints < 0 || flame.DecayPoints > FlameMaxLevel {
		bad("demon.decay_points", "must be between 0 and %d, got %d", FlameMaxLevel, flame.DecayPoints)
	}
	positive("demon.decay_interval", flame.DecayInterval)
	if tuning.SnowmanPrice < 0 {
		bad("snowman.price", "must not be negative, got %d", tuning.SnowmanPrice)
	}
	for _, drop := range []struct {
		name   string
		chance int
	}{{"normal", tuning.SnowmanDrops.Normal}, {"rare", tuning.SnowmanDrops.Rare}, {"epic", tuning.SnowmanDrops.Epic}} {
		if drop.chance < 0 || drop.chance > 100 {
			bad("snowman.drops."+drop.name, "must be between 0 and 100, got %d", drop.chance)
		}
	}
	atLeast("quotes.every_messages", tuning.Quotes.EveryMessages, 1)
	atLeastZero("quotes.min_interval", tuning.Quotes.MinInterval)

	aura := tuning.Aura
	if aura.NiceAt < 1 || aura.NiceAt > int(AuraMax) {
		bad("aura.nice_at", "must be between 1 and %d, got %d", AuraMax, aura.NiceAt)
	}
	if aura.NaughtyAt > -1 || aura.NaughtyAt < int(AuraMin) {
		bad("aura.naughty_at", "must be between %d and -1, got %d", AuraMin, aura.NaughtyAt)
	}
	atLeastZero("aura.send_cooldown", aura.SendCooldown)
	percent("aura.daily_limit", aura.DailyLimit)
	atLeast("aura.daily_coal", aura.DailyCoal, 0)
	if aura.WaterNeutral < 0 || aura.WaterNeutral > int(AuraMax)-1 {
		bad("aura.water_neutral", "must be between 0 and %d, got %d", AuraMax-1, aura.WaterNeutral)
	}
	atLeast("aura.nice.daily_extra_gifts", aura.Nice.DailyExtraGifts, 0)
	atLeast("aura.nice.water_extra_points", aura.Nice.WaterExtraPoints, 0)
	percent("aura.nice.miss_hp_loss_percent", aura.Nice.MissHPLossPercent)
	percent("aura.nice.boss_damage_bonus_percent", aura.Nice.BossDamageBonusPercent)
	atLeast("aura.naughty.water_less_points", aura.Naughty.WaterLessPoints, 0)
	percent("aura.naughty.miss_hp_loss_percent", aura.Naughty.MissHPLossPercent)
	atLeast("aura.naughty.daily_yellow_snowballs", aura.Naughty.DailyYellowSnowballs, 0)
	atLeastZero("aura.naughty.rain_claim_cooldown", aura.Naughty.RainClaimCooldown)
	percent("aura.naughty.rain_double_percent", aura.Naughty.RainDoublePercent)
	if aura.Naughty.LossCoal < 0 {
		bad("aura.naughty.loss_coal", "must not be negative, got %d", aura.Naughty.LossCoal)
	}
	return errors.Join(problems...)
}

// FormatHundredths writes hundredths of a unit without trailing zeros: 7500 is "75",
// 525 is "5.25", and 750 is "7.5".
func FormatHundredths(value int) string {
	text := strconv.FormatFloat(float64(value)/100, 'f', 2, 64)
	text = strings.TrimRight(text, "0")
	return strings.TrimSuffix(text, ".")
}
