package gifttext

import (
	"errors"
	"fmt"
	"strings"

	"github.com/NiltonDuarte/milky-xmas/src/internal/app"
	"github.com/NiltonDuarte/milky-xmas/src/internal/core"
)

// The snowman builder and its viewer are "/snowman build" and "/snowman view".
const (
	SnowmanCommand = "snowman"
	SnowmanBuild   = "build"
	SnowmanView    = "view"
)

// SnowmanUnavailable is shown when the snowman could not be read or saved.
const SnowmanUnavailable = "Could not reach your snowman. Try again."

// SnowmanPartName is how a part is named to players.
func SnowmanPartName(part core.SnowmanPart) string {
	switch part {
	case core.SnowmanEyes:
		return "Eyes"
	case core.SnowmanNose:
		return "Nose"
	case core.SnowmanMouth:
		return "Mouth"
	case core.SnowmanArms:
		return "Arms"
	case core.SnowmanButtons:
		return "Chest"
	case core.SnowmanGround:
		return "Feet"
	case core.SnowmanHat:
		return "Hat"
	}
	return string(part)
}

// SnowmanItemName is an item as a player reads it, such as "Fairy wings (arms)".
func SnowmanItemName(item core.SnowmanItem) string {
	return snowmanChoiceName(item.Part, item.Option) + " (" + strings.ToLower(SnowmanPartName(item.Part)) + ")"
}

// SnowmanPartEmoji is the emoji next to a part's name.
func SnowmanPartEmoji(part core.SnowmanPart) string {
	switch part {
	case core.SnowmanEyes:
		return "👀"
	case core.SnowmanNose:
		return "🥕"
	case core.SnowmanMouth:
		return "👄"
	case core.SnowmanArms:
		return "🌿"
	case core.SnowmanButtons:
		return "⚫"
	case core.SnowmanGround:
		return "🌱"
	case core.SnowmanHat:
		return "🎩"
	}
	return "⛄"
}

var snowmanItemEmojis = map[core.SnowmanItem]string{
	{Part: core.SnowmanHat, Option: "santa"}:           "🎅",
	{Part: core.SnowmanHat, Option: "antlers"}:         "🦌",
	{Part: core.SnowmanHat, Option: "devil"}:           "😈",
	{Part: core.SnowmanHat, Option: "scout"}:           "⛺",
	{Part: core.SnowmanHat, Option: "fairy"}:           "🧚",
	{Part: core.SnowmanHat, Option: "bunny"}:           "🐰",
	{Part: core.SnowmanHat, Option: "hijab"}:           "🧕",
	{Part: core.SnowmanHat, Option: "cow"}:             "🐄",
	{Part: core.SnowmanHat, Option: "goat"}:            "🐏",
	{Part: core.SnowmanHat, Option: "hen"}:             "🐔",
	{Part: core.SnowmanHat, Option: "angel"}:           "😇",
	{Part: core.SnowmanHat, Option: "horns"}:           "🐐",
	{Part: core.SnowmanEyes, Option: "coal"}:           "🌑",
	{Part: core.SnowmanEyes, Option: "lashes"}:         "👁️",
	{Part: core.SnowmanEyes, Option: "evil"}:           "👿",
	{Part: core.SnowmanEyes, Option: "scout"}:          "🔭",
	{Part: core.SnowmanEyes, Option: "fairy"}:          "✨",
	{Part: core.SnowmanEyes, Option: "bunny"}:          "🐇",
	{Part: core.SnowmanEyes, Option: "goat"}:           "🐐",
	{Part: core.SnowmanEyes, Option: "pigeon"}:         "🕊️",
	{Part: core.SnowmanEyes, Option: "hen"}:            "🐔",
	{Part: core.SnowmanNose, Option: "carrot"}:         "🥕",
	{Part: core.SnowmanNose, Option: "reindeer"}:       "🦌",
	{Part: core.SnowmanNose, Option: "bat"}:            "🦇",
	{Part: core.SnowmanNose, Option: "fairy"}:          "🌸",
	{Part: core.SnowmanNose, Option: "bunny"}:          "🍊",
	{Part: core.SnowmanNose, Option: "cow"}:            "🐮",
	{Part: core.SnowmanNose, Option: "pigeon"}:         "🐦",
	{Part: core.SnowmanNose, Option: "hen"}:            "🐤",
	{Part: core.SnowmanMouth, Option: "stones"}:        "🪨",
	{Part: core.SnowmanMouth, Option: "smile"}:         "🙂",
	{Part: core.SnowmanMouth, Option: "fangs"}:         "🧛",
	{Part: core.SnowmanMouth, Option: "straight"}:      "😐",
	{Part: core.SnowmanMouth, Option: "lips"}:          "💋",
	{Part: core.SnowmanMouth, Option: "bunny"}:         "🥕",
	{Part: core.SnowmanMouth, Option: "cow"}:           "🌾",
	{Part: core.SnowmanMouth, Option: "hen"}:           "🍅",
	{Part: core.SnowmanArms, Option: "branches"}:       "🌿",
	{Part: core.SnowmanArms, Option: "hooves"}:         "🐾",
	{Part: core.SnowmanArms, Option: "wings"}:          "🪽",
	{Part: core.SnowmanArms, Option: "hands"}:          "🧤",
	{Part: core.SnowmanArms, Option: "fairy"}:          "🦋",
	{Part: core.SnowmanButtons, Option: "coal"}:        "⚫",
	{Part: core.SnowmanButtons, Option: "fur"}:         "🧶",
	{Part: core.SnowmanButtons, Option: "abs"}:         "💪",
	{Part: core.SnowmanButtons, Option: "neckerchief"}: "🧣",
	{Part: core.SnowmanButtons, Option: "corset"}:      "🎀",
	{Part: core.SnowmanButtons, Option: "hijab"}:       "🧕",
	{Part: core.SnowmanButtons, Option: "goat"}:        "🧔",
	{Part: core.SnowmanButtons, Option: "cow"}:         "🥛",
	{Part: core.SnowmanGround, Option: "snow"}:         "❄️",
	{Part: core.SnowmanGround, Option: "grass"}:        "🌱",
	{Part: core.SnowmanGround, Option: "coal"}:         "🔥",
	{Part: core.SnowmanGround, Option: "boots"}:        "🥾",
	{Part: core.SnowmanGround, Option: "elf"}:          "🧝",
	{Part: core.SnowmanGround, Option: "pigeon"}:       "🪵",
}

// SnowmanItemEmoji is the emoji shown next to an item in the builder's menus.
func SnowmanItemEmoji(part core.SnowmanPart, option string) string {
	if option == core.SnowmanNone {
		return "🚫"
	}
	if emoji, ok := snowmanItemEmojis[core.SnowmanItem{Part: part, Option: option}]; ok {
		return emoji
	}
	return SnowmanPartEmoji(part)
}

// SnowmanListName is the name of a list, as players know it.
func SnowmanListName(list core.AuraList) string {
	switch list {
	case core.NiceList:
		return "Nice"
	case core.NaughtyList:
		return "Naughty"
	}
	return "neutral"
}

func snowmanChoiceName(part core.SnowmanPart, id string) string {
	if option, ok := core.FindSnowmanOption(part, id); ok {
		return option.Name
	}
	return id
}

// SnowmanParts lists what the snowman wears, one part to a line. A part left bare is not listed.
func SnowmanParts(snowman core.Snowman) string {
	var lines []string
	for _, part := range core.SnowmanParts {
		if choice := snowman.Choice(part); choice != core.SnowmanNone && choice != "" {
			lines = append(lines, fmt.Sprintf("%s **%s:** %s", SnowmanPartEmoji(part), SnowmanPartName(part), snowmanChoiceName(part, choice)))
		}
	}
	if len(lines) == 0 {
		return "A bare snowman, with nothing on it yet."
	}
	return strings.Join(lines, "\n")
}

func snowballs(count int64) string {
	if count == 1 {
		return "1 Snowball"
	}
	return fmt.Sprintf("%d Snowballs", count)
}

// SnowmanBuilder is the text under the builder's menus: what saving costs, a note if any, and how to
// find more items. The menus themselves show the choices.
func SnowmanBuilder(sheet app.SnowmanSheet, note string) string {
	text := ""
	switch {
	case sheet.Saved:
		text += "-# Changing your snowman is free. Press Save when you are happy with it."
	case sheet.Snowballs >= sheet.Price:
		text += fmt.Sprintf("-# Building costs %s and you have %d. Press Build when you are happy with it.", snowballs(sheet.Price), sheet.Snowballs)
	default:
		text += fmt.Sprintf("-# Building costs %s and you have %d. Get more from your gifts with `/open gift`.", snowballs(sheet.Price), sheet.Snowballs)
	}
	text += "\n🎁 Open gifts for a chance to find a new item."
	if note != "" {
		text += "\n" + note
	}
	return text
}

// SnowmanSaved is what the player is told after saving.
func SnowmanSaved(built app.SnowmanBuilt) string {
	if built.First {
		if built.Charged == 0 {
			return "⛄ **Your snowman is built!** It was free."
		}
		return fmt.Sprintf("⛄ **Your snowman is built!** It cost %s, and you have %d left.", snowballs(built.Charged), built.Snowballs)
	}
	return "⛄ **Your snowman was changed.** That was free."
}

// SnowmanAnnouncement is the public notice of a snowman that was just built.
func SnowmanAnnouncement(mention string) string {
	return fmt.Sprintf("⛄ %s built a snowman! See it with `/snowman view`.", mention)
}

// SnowmanShown is the text with a snowman picture the player shows to others.
func SnowmanShown(mention string) string {
	return fmt.Sprintf("⛄ %s's snowman", mention)
}

// SnowmanOf is the text of a viewed snowman.
func SnowmanOf(name string, snowman core.Snowman) string {
	return fmt.Sprintf("### ⛄ %s's snowman\n%s", name, SnowmanParts(snowman))
}

// SnowmanNone tells a player that nobody built a snowman yet.
func SnowmanNone(name string, self bool) string {
	if self {
		return "You have no snowman yet. Build one with `/snowman build`."
	}
	return fmt.Sprintf("%s has no snowman yet.", name)
}

// SnowmanRejection explains why a snowman could not be saved. It is empty for other errors.
func SnowmanRejection(err error) string {
	var listOnly core.SnowmanListError
	var price core.SnowmanPriceError
	var locked core.SnowmanLockedError
	switch {
	case errors.As(err, &locked):
		return fmt.Sprintf("You have not found the %s yet. Items drop from the gifts you open with `/open gift`.", strings.ToLower(locked.Option.Name))
	case errors.As(err, &listOnly):
		return fmt.Sprintf("Only the %s list can wear the %s.", SnowmanListName(listOnly.Option.Only), strings.ToLower(listOnly.Option.Name))
	case errors.As(err, &price):
		return fmt.Sprintf("A snowman costs %s and you have %d. Normal Snowballs only: Yellow ones do not count. Open gifts with `/open gift` to find more.", snowballs(price.Price), price.Have)
	case errors.Is(err, core.ErrSnowmanOption):
		return "Choose a part and an option from the list."
	case errors.Is(err, app.ErrInvalidRecipient):
		return "Choose another player in this server."
	}
	return ""
}

// SnowmanChoices lists every part with its options, for the local chat. An item the player has not
// found yet is marked.
func SnowmanChoices(found core.SnowmanItems) string {
	var text strings.Builder
	for _, part := range core.SnowmanParts {
		ids := make([]string, 0, 5)
		for _, option := range core.SnowmanOptions(part) {
			id := option.ID
			if option.Exclusive() {
				id += " (" + SnowmanListName(option.Only) + " list)"
			} else if !found.Owns(part, option.ID) {
				id += " (not found yet)"
			}
			ids = append(ids, id)
		}
		fmt.Fprintf(&text, "%s: %s\n", part, strings.Join(ids, ", "))
	}
	return strings.TrimSpace(text.String())
}
