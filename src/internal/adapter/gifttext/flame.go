package gifttext

import (
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/NiltonDuarte/milky-xmas/src/internal/app"
	"github.com/NiltonDuarte/milky-xmas/src/internal/core"
)

// The demon's flame is reached with "/fire festival". In Discord it opens a panel with buttons; the local
// chat has no buttons, so "feed" and "dedicate <player>" stand in for them.
const (
	FireCommand  = "fire"
	FireFestival = "festival"
	FireFeed     = "feed"
	FireDedicate = "dedicate"
)

const (
	BurnUnavailable = "Could not burn the Coal. Try again."
	// BurnNotPosted is shown in the panel when a dedication burned its Coal but the post failed.
	BurnNotPosted = "🔥 Your Coal burned, but I couldn't post it in this channel."
	// FestivalOutOfDate answers a button or menu of a panel the bot no longer knows.
	FestivalOutOfDate = "These buttons are out of date. Run `/fire festival` again."
	// ChooseAnotherPlayer answers a dedication to the burner, to a bot or to somebody not in the server.
	ChooseAnotherPlayer = "Choose another player in this server to dedicate it to."
)

// What the flame's text tells the player to do to keep it burning, by where it is shown.
const (
	hintPanel   = "Press **Feed the flame** to keep it burning."
	hintChat    = "Use /fire festival feed to keep it burning."
	hintChannel = "Use /fire festival to keep it burning."
)

// flameBar is ten squares, one for each started tenth of the flame.
func flameBar(level int) string {
	filled := min(10, (level+9)/10)
	return strings.Repeat("🟧", filled) + strings.Repeat("⬜", 10-filled)
}

// flameMood says how the flame is doing.
func flameMood(level int) string {
	switch core.FlameStageAt(level) {
	case core.FlameOut:
		return "🕯️ The flame is out! Feed it Coal to light it again."
	case core.FlameLow:
		return "🔥 The flame is low. The demon is getting cold!"
	case core.FlameSteady:
		return "🔥 The flame is steady."
	case core.FlameRoaring:
		return "🔥 The flame is roaring!"
	default:
		return "🔥 The flame is at full strength!"
	}
}

// medals are the players the festival ranks. The guide ranks everybody.
var medals = []string{"🥇", "🥈", "🥉"}

// rankingLimit is the most characters of the guide's ranking: Discord takes 4000 in a message, and the
// topic needs its part.
const rankingLimit = 2800

// FlameRankingUnavailable stands in for the ranking when the flame cannot be read.
const FlameRankingUnavailable = "Could not load the ranking. Try again."

// FlameRanking lists every player who burned Coal, the most first. A ranking too long for one message ends
// by saying how many players it left out.
func FlameRanking(flame core.Flame, mention func(string) string) string {
	burners := flame.TopBurners(len(flame.Burned))
	if len(burners) == 0 {
		return "### 🏆 Who burned the most Coal\nNobody has burned Coal for the demon yet."
	}
	text := "### 🏆 Who burned the most Coal"
	for i, burner := range burners {
		place := fmt.Sprintf("%d.", i+1)
		if i < len(medals) {
			place = medals[i]
		}
		line := fmt.Sprintf("\n%s %s · %d Coal", place, mention(burner.Member), burner.Coal)
		if utf8.RuneCountInString(text+line) > rankingLimit {
			return text + fmt.Sprintf("\n-# …and %d more", len(burners)-i)
		}
		text += line
	}
	return text
}

// flameText describes the flame: its level, its mood, and the three players who burned the most Coal.
func flameText(flame core.Flame, rules core.FlameRules, now time.Time, mention func(string) string, hint string) string {
	var text strings.Builder
	fmt.Fprintf(&text, "## 😈 The Demon's Flame\n%s  **%d%%** 🔥\n%s", flameBar(flame.Level), flame.Level, flameMood(flame.Level))
	if rules.EventOver(now) {
		text.WriteString("\n🎁 The event has ended. This is the flame's final state.")
	} else {
		fmt.Fprintf(&text, "\n-# %s %s", flameLoss(rules), hint)
	}
	top := flame.TopBurners(len(medals))
	if len(top) == 0 {
		text.WriteString("\nNobody has burned Coal for the demon yet.")
		return text.String()
	}
	text.WriteString("\n**Top burners**")
	for i, burner := range top {
		fmt.Fprintf(&text, "\n%s %s · %d Coal", medals[i], mention(burner.Member), burner.Coal)
	}
	return text.String()
}

// FlameBlocks is the flame in the Discord panel, whose buttons feed it.
func FlameBlocks(flame core.Flame, rules core.FlameRules, now time.Time, mention func(string) string) []string {
	return []string{flameText(flame, rules, now, mention, hintPanel)}
}

// Flame is what "/fire festival" shows in the local chat.
func Flame(flame core.Flame, rules core.FlameRules, now time.Time, mention func(string) string) string {
	return flameText(flame, rules, now, mention, hintChat)
}

// threw is the receipt the player sees after burning Coal: all they threw since they opened the festival,
// and what they have left. dedicatedTo is who the last piece was dedicated to, or empty.
func threw(burning app.Burning, dedicatedTo string) string {
	text := fmt.Sprintf("### 🔥 You threw %s into the flame! +%d%%", coal(burning.Used), burning.Added)
	if dedicatedTo != "" {
		text += fmt.Sprintf("\n💝 1 Coal dedicated to %s", dedicatedTo)
	}
	return text + fmt.Sprintf("\n🪨 You have **%s** left", coal(int(burning.Left)))
}

// BurnedBlocks is the Discord panel after the player burned Coal, with the receipt last, right above the
// button they pressed. burning adds up every press since the panel was opened. dedicatedTo is a player's mention,
// or empty when the burning was not dedicated.
func BurnedBlocks(burning app.Burning, dedicatedTo string, flame core.Flame, rules core.FlameRules, now time.Time, mention func(string) string) []string {
	return []string{flameText(flame, rules, now, mention, hintPanel), threw(burning, dedicatedTo)}
}

// Burned is BurnedBlocks for the local chat.
func Burned(burning app.Burning, dedicatedTo string, flame core.Flame, rules core.FlameRules, now time.Time, mention func(string) string) string {
	return threw(burning, dedicatedTo) + "\n" + flameText(flame, rules, now, mention, hintChat)
}

// DedicatedPostBlocks is the post in the channel when a player dedicates a burning to another one.
func DedicatedPostBlocks(burner, dedicatedTo string, pieces int, flame core.Flame, rules core.FlameRules, now time.Time, mention func(string) string) []string {
	first := fmt.Sprintf("🔥 %s threw %s into the demon's flame and dedicated it to %s! 💝", mention(burner), coal(pieces), dedicatedTo)
	return []string{first, flameText(flame, rules, now, mention, hintChannel)}
}

// BurnRejection explains why Coal was not burned. It is empty for unexpected errors.
func BurnRejection(err error, rules core.FlameRules) string {
	var short app.NotEnoughCoalError
	switch {
	case errors.Is(err, app.ErrNoCoal):
		return "🪨 You have no Coal to burn."
	case errors.As(err, &short):
		return fmt.Sprintf("🪨 You only have %s.", coal(int(short.Have)))
	case errors.Is(err, core.ErrFlameFull):
		return "🔥 The flame cannot burn any higher. Try again later!"
	case errors.Is(err, core.ErrFlameEventOver):
		return "🔥 The event is over, so the flame can't be fed any more."
	default:
		return ""
	}
}

// FlameEventOverBlocks is the reply to a burning after the event, with the flame's final state.
func FlameEventOverBlocks(flame core.Flame, rules core.FlameRules, now time.Time, mention func(string) string) []string {
	return []string{BurnRejection(core.ErrFlameEventOver, rules), flameText(flame, rules, now, mention, hintPanel)}
}

// flameLoss words how much the flame loses every period.
func flameLoss(rules core.FlameRules) string {
	if rules.DecayPoints == 0 {
		return fmt.Sprintf("Each piece of Coal adds %d%%.", rules.CoalPoints)
	}
	return fmt.Sprintf("The flame loses %d%% every %s, and each piece of Coal adds %d%%.", rules.DecayPoints, interval(rules.DecayInterval), rules.CoalPoints)
}

// coal words an amount of Coal: "1 Coal", "3 Coal".
func coal(amount int) string { return fmt.Sprintf("%d Coal", amount) }
