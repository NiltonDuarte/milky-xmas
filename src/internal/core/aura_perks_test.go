package core

import (
	"testing"
	"time"
)

func TestAuraListsAndPerks(t *testing.T) {
	rules := DefaultAuraRules()
	for aura, want := range map[Aura]AuraList{25: NiceList, 24: NeutralList, 0: NeutralList, -24: NeutralList, -25: NaughtyList} {
		if got := rules.List(aura); got != want {
			t.Errorf("List(%d) = %q, want %q", aura, got, want)
		}
	}
	// The record holds 3 Rare gifts, one of them just claimed.
	for _, tt := range []struct {
		aura  Aura
		roll  int
		gifts int64
		bonus DailyBonus
	}{
		{aura: 25, roll: 999, gifts: 4, bonus: DailyBonus{Gifts: 1}},
		{aura: 0, roll: 499, gifts: 3, bonus: DailyBonus{Neutral: true, GiftPercent: 50}},
		{aura: 0, roll: 500, gifts: 2, bonus: DailyBonus{Neutral: true, GiftPercent: 50, CoalInstead: true, Coal: 1}},
		{aura: -12, roll: 299, gifts: 3, bonus: DailyBonus{Neutral: true, GiftPercent: 30}},
		{aura: -20, roll: 170, gifts: 2, bonus: DailyBonus{Neutral: true, GiftPercent: 17, CoalInstead: true, Coal: 1}},
		{aura: -24, roll: 99, gifts: 3, bonus: DailyBonus{Neutral: true, GiftPercent: 10}},
		{aura: 20, roll: 899, gifts: 3, bonus: DailyBonus{Neutral: true, GiftPercent: 90}},
		{aura: 24, roll: 980, gifts: 2, bonus: DailyBonus{Neutral: true, GiftPercent: 98, CoalInstead: true, Coal: 1}},
		{aura: -25, roll: 0, gifts: 3, bonus: DailyBonus{YellowSnowballs: 1, Coal: 1}},
	} {
		got, bonus := rules.AddDailyBonus(GiftRecord{Aura: tt.aura, Inventory: Inventory{Rare: 3}}, RareGift, tt.roll)
		if bonus != tt.bonus || got.Inventory.Rare != tt.gifts ||
			got.Inventory.YellowSnowballs != tt.bonus.YellowSnowballs || got.Inventory.Coal != tt.bonus.Coal {
			t.Errorf("daily bonus at %d, roll %d = %+v, %+v", tt.aura, tt.roll, got.Inventory, bonus)
		}
	}
	if rules.DailyAmountRoll(0, 9) != 0 || rules.DailyAmountRoll(-24, 9) != 0 || rules.DailyAmountRoll(25, 9) != 9 || rules.DailyAmountRoll(-25, 9) != 9 {
		t.Error("only a neutral player claims a single gift")
	}
	for aura, want := range map[Aura]WaterDeed{50: GoodWatering, 4: GoodWatering, 3: NeutralWatering, 0: NeutralWatering,
		-3: NeutralWatering, -4: BadWatering, -50: BadWatering} {
		if got := rules.WaterDeed(aura); got != want {
			t.Errorf("watering at %d = deed %d, want %d", aura, got, want)
		}
	}
	noMiddle := rules
	noMiddle.WaterNeutral = 0
	if noMiddle.WaterDeed(1) != GoodWatering || noMiddle.WaterDeed(0) != NeutralWatering || noMiddle.WaterDeed(-1) != BadWatering {
		t.Error("without a middle zone, only 0 is no deed")
	}
	if !rules.RainDoubles(-25, 24) || rules.RainDoubles(-25, 25) || rules.RainDoubles(0, 0) || rules.RainDoubles(50, 0) {
		t.Error("only the Naughty list doubles, one time in four")
	}
	if rules.WaterPoints(25, 2) != 3 || rules.WaterPoints(24, 2) != 2 || rules.WaterPoints(-25, 2) != 1 || rules.WaterPoints(-50, 1) != 1 {
		t.Error("the Nice list waters more and the Naughty list less, but never nothing")
	}
	if perks := rules.GrinchPerks(0, DefaultTuning().Grinch); perks != nil {
		t.Errorf("neutral perks = %+v", perks)
	}
}

func TestGrinchAppliesListPerks(t *testing.T) {
	rules, aura := classicFight(DefaultTuning().Grinch), DefaultAuraRules()
	now := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	fight := Grinch{ID: "fight", Phase: GrinchSnowballs, StartedAt: now, HP: GrinchBossHP,
		Joined: map[string]bool{}, PlayerDamage: map[string]int{}, DamageDealt: map[string]GrinchDamage{}, Accepted: map[string]bool{}}
	hit := func(member string, value Aura) {
		fight.Move(rules, GrinchMove{Phase: GrinchSnowballs, At: now, Member: member, RequestID: member, Perks: aura.GrinchPerks(value, rules)})
	}
	hit("nice", 50)
	if got := GrinchBossHP - fight.HP; got != 500 {
		t.Errorf("nice snowball = %d, want 500", got)
	}
	before := fight.HP
	hit("naughty", -50)
	if got := before - fight.HP; got != rules.SnowballDamage {
		t.Errorf("naughty snowball = %d, want %d", got, rules.SnowballDamage)
	}

	fight.Phase, fight.TimedAt, fight.Board, fight.DefenseRound, fight.DefensePlayers = GrinchDefense, now, 1, 1, 2
	miss := func(member, request string) string {
		return fight.Move(rules, GrinchMove{Phase: GrinchDefense, At: now, Member: member, RequestID: request, Slot: 7, DefenseRound: fight.DefenseRound, NextBoard: 1})
	}
	if reply := miss("nice", "miss-nice"); reply != SnowflakeHit(34) || fight.PlayerDamage["nice"] != 34 {
		t.Errorf("nice miss = %q, %d", reply, fight.PlayerDamage["nice"])
	}
	if reply := miss("naughty", "miss-naughty"); reply != SnowflakeHit(10) || fight.PlayerDamage["naughty"] != 10 {
		t.Errorf("naughty miss = %q, %d", reply, fight.PlayerDamage["naughty"])
	}

	fight.Phase = GrinchEscaped
	rewards := fight.LossRewards(rules)
	if rewards["naughty"].Coal != 0 || rewards["nice"].Coal != rules.LossCoal || rewards["naughty"].YellowSnowballs != 2 {
		t.Errorf("loss rewards = %+v", rewards)
	}
}

func TestAuraMovesAtMostTheDailyLimit(t *testing.T) {
	rules := DefaultAuraRules()
	now := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	record := GiftRecord{}
	move := func(points int, at time.Time, want Aura) {
		t.Helper()
		after := record
		after.Aura = record.Aura.Move(1, points)
		record = rules.LimitDaily(record, after, at)
		if record.Aura != want {
			t.Fatalf("move %d = aura %d, want %d", points, record.Aura, want)
		}
	}
	move(EpicGiftPoints, now, 15)
	move(5, now, 15)
	move(-10, now, 5) // Each direction has its own limit.
	move(-10, now, 0)
	move(-10, now, 0)
	tomorrow := now.Add(17 * time.Hour) // 05:00 UTC, midnight EST.
	move(10, now.Add(16*time.Hour), 0)  // 04:00 UTC is still the same EST day.
	move(10, tomorrow, 10)
	move(10, tomorrow, 15)
	rules.DailyLimit = 0
	move(30, tomorrow, 45)
}
