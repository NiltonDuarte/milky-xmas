package gifttext

import (
	"errors"
	"fmt"
	"strings"

	"github.com/NiltonDuarte/milky-xmas/src/internal/app"
	"github.com/NiltonDuarte/milky-xmas/src/internal/core"
)

const (
	OpenCommand     = "open"
	OpenUnavailable = "Could not open your gift. Try again."
)

// OpenedGift tells a player what was in the gifts of the rarity.
func OpenedGift(rarity core.GiftRarity, opened app.OpenedGift) string {
	if len(opened.Surprises) != 1 {
		return openedMany(rarity, opened)
	}
	var found string
	switch opened.Surprises[0] {
	case core.SurpriseSnowball:
		found = "❄️ You found 1 Snowball."
	case core.SurpriseCoal:
		found = CoalEmoji + " You found 1 Coal."
	case core.SurpriseYellow:
		found = "🟡 You found 1 Yellow Snowball."
	case core.SurpriseQuote:
		found = Quote(opened.Quote)
	case core.SurpriseSnowballs:
		found = fmt.Sprintf("❄️ You found %d Snowballs.", core.SurpriseSnowballCount)
	case core.SurpriseExtraWatering:
		found = "💧 You found an extra watering! Your next /water can skip the wait."
	case core.SurpriseShield:
		found = "🛡️ You found a shield! It blocks the Grinch's next hit."
	case core.SurpriseGifts:
		found = fmt.Sprintf("🎁 You found %d normal gifts.", core.SurpriseGiftCount)
	}
	return fmt.Sprintf("🎁 You opened a %s gift!\n%s", rarity, found) + snowmanItemsFound(opened.Items)
}

// snowmanItemsFound is the line that tells a player about the snowman items in their gifts. It is
// empty, with its own line break, when there are none.
func snowmanItemsFound(items []core.SnowmanItem) string {
	if len(items) == 0 {
		return ""
	}
	names := make([]string, len(items))
	for i, item := range items {
		names[i] = "**" + SnowmanItemName(item) + "**"
	}
	if len(items) == 1 {
		return "\n⛄ You also found a snowman item: " + names[0] + "! Use it in `/snowman build`."
	}
	return fmt.Sprintf("\n⛄ You also found %d snowman items: %s. Use them in `/snowman build`.", len(items), strings.Join(names, ", "))
}

// openedMany adds the surprises up, one line for each kind of item found.
func openedMany(rarity core.GiftRarity, opened app.OpenedGift) string {
	count := map[core.Surprise]int64{}
	for _, surprise := range opened.Surprises {
		count[surprise]++
	}
	lines := []string{fmt.Sprintf("🎁 You opened %d %s gifts! You found:", len(opened.Surprises), rarity)}
	add := func(amount int64, format string) {
		if amount > 0 {
			lines = append(lines, fmt.Sprintf(format, amount, plural(amount)))
		}
	}
	add(count[core.SurpriseSnowball]+core.SurpriseSnowballCount*count[core.SurpriseSnowballs], "❄️ %d Snowball%s")
	if coal := count[core.SurpriseCoal]; coal > 0 {
		lines = append(lines, fmt.Sprintf("%s %d Coal", CoalEmoji, coal))
	}
	add(count[core.SurpriseYellow], "🟡 %d Yellow Snowball%s")
	add(count[core.SurpriseExtraWatering], "💧 %d extra watering%s")
	add(count[core.SurpriseShield], "🛡️ %d shield%s")
	add(core.SurpriseGiftCount*count[core.SurpriseGifts], "🎁 %d normal gift%s")
	if quotes := count[core.SurpriseQuote]; quotes > 0 {
		add(quotes, "💬 %d Christmas quote%s")
		if quotes > 1 {
			lines = append(lines, "Here is one of them:")
		}
		lines = append(lines, Quote(opened.Quote))
	}
	return strings.Join(lines, "\n") + snowmanItemsFound(opened.Items)
}

// OpenRejection explains why the quantity of gifts was not opened. It is empty for unexpected errors.
func OpenRejection(err error, quantity int64) string {
	switch {
	case errors.Is(err, core.ErrGiftRarity):
		return "Choose normal, rare, or epic."
	case errors.Is(err, core.ErrOpenQuantity):
		return fmt.Sprintf("Open from 1 to %d gifts at a time.", core.MaxOpenedGifts)
	case errors.Is(err, core.ErrInsufficientGift) && quantity > 1:
		return "You don't have that many gifts of that rarity."
	case errors.Is(err, core.ErrInsufficientGift):
		return "You don't have a gift of that rarity."
	default:
		return ""
	}
}
