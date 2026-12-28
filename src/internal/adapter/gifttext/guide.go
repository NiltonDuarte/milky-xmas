package gifttext

import (
	"fmt"
	"strings"
	"time"

	"github.com/NiltonDuarte/milky-xmas/src/internal/core"
)

const GuideCommand = "guide"

// GuideStart is the topic a guide opens on.
const GuideStart = "start"

// GuideTopics are the choices of the guide's drop-down, in order.
var GuideTopics = []StatsChoice{
	{Value: GuideStart, Label: "Start here", Emoji: "🎄"},
	{Value: "gifts", Label: "Gifts and stocking", Emoji: "🎁"},
	{Value: "drops", Label: "Gift drops", Emoji: "📦"},
	{Value: "aura", Label: "Naughty and Nice List", Emoji: "😇"},
	{Value: "snowballs", Label: "Snowball Fight", Emoji: "❄️"},
	{Value: "snowman", Label: "Snowman builder", Emoji: "⛄"},
	{Value: "grinch", Label: "Grinch fight", Emoji: "👽"},
	{Value: "tree", Label: "Christmas tree", Emoji: "🌲"},
	{Value: GuideDemon, Label: "Demon's flame", Emoji: "😈"},
	{Value: "advent", Label: "Advent calendar", Emoji: "📅"},
	{Value: "more", Label: "Stats and more", Emoji: "📊"},
	{Value: UpdatesTopic, Label: "Updates & Known issues", Emoji: "📰"},
}

// GuideDemon is the topic of the demon's flame. The adapters add FlameRanking to it, which needs the flame.
const GuideDemon = "demon"

// Guide explains one topic of the event with the numbers in use. It reports false for an unknown
// topic.
func Guide(topic string, tuning core.Tuning) ([]string, bool) {
	switch topic {
	case GuideStart:
		return guideStart(), true
	case "gifts":
		return guideGifts(tuning), true
	case "drops":
		return guideDrops(tuning), true
	case "aura":
		return guideAura(tuning), true
	case "snowballs":
		return guideSnowballs(tuning), true
	case "snowman":
		return guideSnowman(tuning), true
	case "grinch":
		return guideGrinch(tuning), true
	case "tree":
		return guideTree(tuning), true
	case GuideDemon:
		return guideDemon(tuning), true
	case "advent":
		return guideAdvent(tuning), true
	case "more":
		return guideMore(), true
	case UpdatesTopic:
		return updatesAndIssues(), true
	}
	return nil, false
}

func guideStart() []string {
	return []string{
		"## 🎄 Milky Xmas guide\nCollect gifts, help the tree, choose between good and bad deeds, and stop the Grinch.\n-# Pick a topic in the menu to read more.",
		"### ☀️ Every day\n" +
			"🎁 `/daily claim` your presents\n" +
			"💧 `/water` the Christmas tree\n" +
			"📅 `/advent calendar` and open the day's door\n" +
			"💬 Chat, and watch for falling gifts and the Grinch",
	}
}

func guideGifts(tuning core.Tuning) []string {
	odds := tuning.Gifts.DailyRarity
	return []string{
		fmt.Sprintf("## 🎁 Gifts and stocking\n"+
			"**`/daily claim`**: 1 to %d gifts, once every %s. They are all of one rarity: Normal %d%%, Rare %d%%, Epic %d%%.\n"+
			"**`/look in-your-stocking`**: your gifts, Snowballs, Coal, shield and extra watering.",
			core.MaxDailyGifts, interval(core.GiftCooldown), odds.Normal, odds.Rare, odds.Epic),
		fmt.Sprintf("### 📬 `/send gift`\n"+
			"Send gifts or Coal to another player. They are told in public, but not who sent it.\n"+
			"Good deeds for each gift: Normal +%d · Rare +%d · Epic +%d\n"+
			"Bad deeds for each %s Coal: +%d",
			core.NormalGiftPoints, core.RareGiftPoints, core.EpicGiftPoints, CoalEmoji, core.CoalPoints),
		fmt.Sprintf("### 🎀 `/open gift`\n"+
			"Spend gifts for surprises, one each. Set `quantity` to open up to %d at once.\n"+
			"**Normal**: 1 Snowball, 1 Coal, 1 🟡 Yellow Snowball or a Christmas quote\n"+
			"**Rare**: %d Snowballs or an extra watering\n"+
			"**Epic**: a Grinch shield or %d normal gifts\n"+
			"-# You can keep one shield and one extra watering at a time.",
			core.MaxOpenedGifts, core.SurpriseSnowballCount, core.SurpriseGiftCount),
		"-# Keep some gifts: they can bring you or a friend back in a Grinch fight.",
	}
}

func guideDrops(tuning core.Tuning) []string {
	drops, rain, aura := tuning.Drops, tuning.Drops.GiftRain, tuning.Aura
	return []string{
		fmt.Sprintf("## 📦 Gift drops\nDrops appear while people chat. Press a button before they are gone: a drop stays open for %s.", span(drops.Lifetime)),
		fmt.Sprintf("### 🎁 Falling gifts\n"+
			"A 1 in %d chance with each message, at least %s apart in a channel. Pick one of the %d boxes. One gift per player, and each box opens once.",
			drops.RandomActiveOneIn, span(drops.RandomActiveMinInterval), core.GiftDropSlots),
		fmt.Sprintf("### 🌧️ Gift Rain\n"+
			"Comes after %d to %d messages. You can collect again every %s, until %d prizes are taken in total. "+
			"%d%% of the time you get %s Coal instead of a gift.",
			rain.MinMessages, rain.MaxMessages, interval(rain.ClaimCooldown), rain.ClaimsToEnd, rain.CoalPercent, CoalEmoji),
		fmt.Sprintf("-# 😇 The Nice list finds better falling gifts. 😈 The Naughty list waits only %s in a Gift Rain and has a %d%% chance of a double gift.",
			span(min(rain.ClaimCooldown, aura.Naughty.RainClaimCooldown)), aura.Naughty.RainDoublePercent),
	}
}

func guideAura(tuning core.Tuning) []string {
	aura, rain := tuning.Aura, tuning.Drops.GiftRain
	rules := fmt.Sprintf("## 😇 Aura 😈\nYour aura goes from %d (bad deeds) to +%d (good deeds). See it with **`/naughty or-nice-list`**.\n", core.AuraMin, core.AuraMax) +
		"**Up:** sending gifts" + waterUp(tuning) + "\n" +
		"**Down:** sending Coal, throwing a 🟡 yellow snowball" + waterDown(tuning) + "\n"
	if aura.SendCooldown > 0 {
		rules += fmt.Sprintf("-# Sends to the same player count once every %s in each direction.\n", interval(aura.SendCooldown))
	}
	if aura.DailyLimit > 0 {
		rules += fmt.Sprintf("-# It moves at most %d points up and %d down a day (EST).\n", aura.DailyLimit, aura.DailyLimit)
	}
	if tuning.Tree.WaterAura > 0 {
		rules += "-# " + waterMiddle(tuning.Aura)
	}
	return []string{
		rules,
		fmt.Sprintf("### 😇 Nice list (+%d or more)\n"+
			"• +%d gift on `/daily claim`\n"+
			"• Your watering adds %d%% more water\n"+
			"• Better odds on falling gifts\n"+
			"• +%d%% damage on the Grinch\n"+
			"• But a hit in the fight costs %d%% HP",
			aura.NiceAt, aura.Nice.DailyExtraGifts, aura.Nice.WaterExtraPoints, aura.Nice.BossDamageBonusPercent, aura.Nice.MissHPLossPercent),
		fmt.Sprintf("### 😈 Naughty list (%d or less)\n"+
			"• +%d 🟡 yellow snowball and +%d %s Coal on `/daily claim`\n"+
			"• %d%% chance of a double Gift Rain gift, and only %s between them\n"+
			"• A hit in the fight costs just %d%% HP\n"+
			"• But your watering adds %d%% less water\n"+
			"• And %s when the Grinch wins",
			aura.NaughtyAt, aura.Naughty.DailyYellowSnowballs, aura.DailyCoal, CoalEmoji, aura.Naughty.RainDoublePercent,
			span(min(rain.ClaimCooldown, aura.Naughty.RainClaimCooldown)), aura.Naughty.MissHPLossPercent,
			aura.Naughty.WaterLessPoints, coalReward(aura.Naughty.LossCoal)),
		fmt.Sprintf("### ⚖️ Neutral (%d to +%d)\n"+
			"• `/daily claim` gives 1 gift or %d %s Coal\n"+
			"• The gift chance is 50%% at 0. It grows toward the Nice list and shrinks toward the Naughty list, where Coal is more likely\n"+
			"• A hit in the fight costs %d%% HP",
			aura.NaughtyAt+1, aura.NiceAt-1, aura.DailyCoal, CoalEmoji, tuning.Grinch.DefenseMissHPLoss),
	}
}

func guideSnowballs(tuning core.Tuning) []string {
	return []string{
		"## ❄️ Snowball Fight\n**`/throw snowball`** at another player. They are told in the channel, and the snowball goes to their stocking.",
		"❄️ **Normal snowball**: just for fun, your aura stays the same\n" +
			"🟡 **Yellow snowball**: a bad deed",
		fmt.Sprintf("### 🧺 Where to get them\n"+
			"❄️ `/open gift` (Normal or Rare) and the final phase of the Grinch fight\n"+
			"🟡 `/open gift` (Normal), losing to the Grinch, and the daily claim of the Naughty list\n"+
			"-# When the Grinch wins or escapes, everyone who joined the fight gets %d 🟡 for each player in it.", tuning.Grinch.LossYellowPerGroupMember),
	}
}

func guideSnowman(tuning core.Tuning) []string {
	return []string{
		fmt.Sprintf("## ⛄ Snowman builder\n**`/snowman build`** builds your own snowman. The first one costs %s of your normal ❄️ Snowballs (🟡 yellow ones do not count); changing it later is free.\n"+
			"**`/snowman view`** shows yours, or another player's, only to you.", snowballs(tuning.SnowmanPrice)),
		"### 🎨 Choose\n" +
			"🎩 Hat · 👀 Eyes · 🥕 Nose · 👄 Mouth, then ⛄ **Body**: 🖐️ Arms · 🧣 Chest · 👣 Feet\n" +
			"Your snowman starts bare. The first page has a menu for the hat, eyes, nose and mouth, and the **Body** button takes you to the menus for the arms, chest and feet. Press the green button to keep it. The picture changes as you choose.",
		fmt.Sprintf("### 🎁 Find the pieces\n"+
			"A few plain pieces (coal eyes, a carrot, stones, branches, coal buttons and snow) are yours from the start. The other pieces drop from the gifts you open with `/open gift`: a chance of %d%% for a normal gift, %d%% for a rare one and %d%% for an epic one, always a piece you do not have yet. "+
			"Pieces you have not found show a 🔒 in the menus.", tuning.SnowmanDrops.Normal, tuning.SnowmanDrops.Rare, tuning.SnowmanDrops.Epic),
		"### 👼 Only for the lists\n" +
			"😇 The **Angel horns** are only for the Nice list, and 😈 the **Little horns** are only for the Naughty list. " +
			"If you leave the list, your snowman is shown without it, and it comes back when you do.\n" +
			"-# Your first snowman is announced in the channel. After a change you can press a button to show it again.",
	}
}

func guideGrinch(tuning core.Tuning) []string {
	grinch := tuning.Grinch
	join := fmt.Sprintf("## 👽 Grinch fight\nHe shows up while people chat in his channel. Press **🎅 Start** to join: the fight begins %s after the first press, or at once with %d players.",
		span(grinch.RegistrationDuration), grinch.EarlyStartPlayers)
	phases := fmt.Sprintf("### ⚔️ Phases\n"+
		"**1. Snowballs**: press ☃️ and bring him down to %s HP within %s\n"+
		"**2. Defense**: press a 🎄 to hide. A ❄️ hits you\n"+
		"**3. Attack**: press ☃️, or 🧊 to hit harder\n"+
		"**4. Final**: ⚔️ attacks, 🎁 puts a Normal, Rare or Epic gift in your stocking, ❄️ gives a Snowball\n"+
		"-# After phase 1 he escapes if he is still standing after %s.",
		core.FormatHundredths(grinch.SnowballsBossHP), span(grinch.SnowballsDuration), span(grinch.FightDuration))
	health := fmt.Sprintf("### ❤️ Your HP\nYou start with 100%%. A ❄️ in the defense costs %d%% HP.", grinch.DefenseMissHPLoss)
	if grinch.CounterattackPercent > 0 {
		health += fmt.Sprintf(" When you attack, there is a %d%% chance he hits you back.", grinch.CounterattackPercent)
	}
	health += " Your aura changes these numbers.\n🛡️ A shield from an Epic gift blocks the next hit."
	if grinch.CanRevive() {
		var gifts []string
		for _, gift := range []struct {
			name string
			hp   int
		}{{"Normal", grinch.ReviveNormalHP}, {"Rare", grinch.ReviveRareHP}, {"Epic", grinch.ReviveEpicHP}} {
			if gift.hp > 0 {
				gifts = append(gifts, fmt.Sprintf("%s %d%% HP", gift.name, gift.hp))
			}
		}
		health += "\n💀 At 0 HP, spend a gift to get back up, or a friend can spend theirs on you: " + strings.Join(gifts, " · ") + "."
		if grinch.LastChance > 0 {
			health += fmt.Sprintf(" If everyone is down, you have %s.", span(grinch.LastChance))
		}
	}
	return []string{join, phases, health, fmt.Sprintf("### 🏆 Rewards\n"+
		"🎁 Gifts based on your final points\n"+
		"❄️ Snowballs you pick in the final phase\n"+
		"If he wins or escapes: %d %s Coal and %d 🟡 for each player who joined\n"+
		"-# The end shows the damage, gift and Snowball leaderboards.",
		grinch.LossCoal, CoalEmoji, grinch.LossYellowPerGroupMember)}
}

func guideTree(tuning core.Tuning) []string {
	tree := tuning.Tree
	water := fmt.Sprintf("## 🌲 Christmas tree\nOne tree for the whole server. It is alive from %d%% water, holds up to %d%%, and %s.\n"+
		"**`/water`**: adds %d%% of water, once every %s.",
		core.TreeFullLevel, core.TreeMaxLevel, treeLoss(tree, interval(tree.DecayInterval)), tree.WaterPoints, interval(tree.WaterCooldown))
	if tree.WaterAura > 0 {
		good, bad := waterSides(tuning.Aura)
		water += fmt.Sprintf(" It also moves your aura %d point%s further toward your side, at +%d or more and %d or less.",
			tree.WaterAura, plural(int64(tree.WaterAura)), good, bad)
	}
	return []string{
		water,
		"💧 An extra watering from a Rare gift lets you skip the wait once.",
		fmt.Sprintf("-# The tree can be watered until %s EST.", tree.EventEnd.In(core.EventZone).Format("January 2, 2006 at 15:04")),
	}
}

func guideDemon(tuning core.Tuning) []string {
	flame := tuning.Flame
	text := fmt.Sprintf("## 😈 Demon's flame\nOne flame for the whole server, from 0%% to %d%%. It starts at %d%%.\n"+
		"**`/fire festival`**: opens the festival, only for you, with the flame and the three players who threw the most Coal. Everybody is ranked below.\n"+
		"**Feed the flame**: throws 1 Coal into it, and each piece adds %d%%. The Coal is gone for good, and it moves no aura.\n"+
		"**Dedicate to someone**: choose a player in the menu, then press the button. It throws 1 Coal in too, and posts in the channel that you dedicated it to them.",
		core.FlameMaxLevel, flame.StartLevel, flame.CoalPoints)
	loss := "-# The flame never falls on its own."
	if flame.DecayPoints > 0 {
		loss = fmt.Sprintf("-# The flame loses %d%% every %s and goes out at 0%%. It gives no bonus and no penalty: it is a goal for the whole server.", flame.DecayPoints, interval(flame.DecayInterval))
	}
	return []string{
		text,
		"Only you see the panel, and feeding the flame posts nothing in the channel. Only a dedication does.",
		loss,
		fmt.Sprintf("-# The flame stops falling and cannot be fed after %s EST.", flame.EventEnd.In(core.EventZone).Format("January 2, 2006 at 15:04")),
	}
}

func guideAdvent(tuning core.Tuning) []string {
	return []string{
		fmt.Sprintf("## 📅 Advent calendar\n**`/advent calendar`** shows your %d doors, in an order that is only yours.", core.AdventDays),
		fmt.Sprintf("A door unlocks each day from December 1, at 00:00 EST. Missed doors can be opened until the event ends, on %s EST, and opened doors can be read again any time.",
			tuning.Tree.EventEnd.In(core.EventZone).Format("January 2, 2006 at 15:04")),
	}
}

func guideMore() []string {
	return []string{
		"## 📊 Stats and more\n" +
			"**`/stats`**: the server's numbers and the leaderboards\n" +
			"**`/help me-milky`**: the list of commands",
		"💬 Some channels share Christmas quotes and poems while people chat.",
	}
}

func coalReward(coal int64) string {
	if coal == 0 {
		return "no " + CoalEmoji + " Coal"
	}
	return fmt.Sprintf("%d %s Coal", coal, CoalEmoji)
}

// interval words a duration after "every": "hour", "24 hours".
func interval(d time.Duration) string {
	return strings.TrimPrefix(span(d), "1 ")
}

// span words a duration: "1 minute", "24 hours", "90 seconds".
func span(d time.Duration) string {
	unit, size := "second", time.Second
	switch {
	case d >= time.Hour && d%time.Hour == 0:
		unit, size = "hour", time.Hour
	case d >= time.Minute && d%time.Minute == 0:
		unit, size = "minute", time.Minute
	}
	count := int(d.Round(time.Second) / size)
	if count != 1 {
		unit += "s"
	}
	return fmt.Sprintf("%d %s", count, unit)
}

// waterSides is the aura from which a watering is a good deed, and the one from which it is a bad deed.
func waterSides(aura core.AuraRules) (good, bad int) {
	return aura.WaterNeutral + 1, -aura.WaterNeutral - 1
}

func waterUp(tuning core.Tuning) string {
	if tuning.Tree.WaterAura == 0 {
		return ""
	}
	good, _ := waterSides(tuning.Aura)
	return fmt.Sprintf(", watering the tree at +%d or more", good)
}

func waterDown(tuning core.Tuning) string {
	if tuning.Tree.WaterAura == 0 {
		return ""
	}
	_, bad := waterSides(tuning.Aura)
	return fmt.Sprintf(", watering the tree at %d or less", bad)
}

// waterMiddle says where watering is no deed.
func waterMiddle(aura core.AuraRules) string {
	if aura.WaterNeutral == 0 {
		return "At 0, watering does not move your aura."
	}
	return fmt.Sprintf("From -%d to +%d, watering does not move your aura.", aura.WaterNeutral, aura.WaterNeutral)
}
