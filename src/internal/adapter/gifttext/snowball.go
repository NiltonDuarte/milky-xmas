package gifttext

import (
	"errors"
	"fmt"

	"github.com/NiltonDuarte/milky-xmas/src/internal/app"
	"github.com/NiltonDuarte/milky-xmas/src/internal/core"
)

// SnowballThrown confirms a throw. A yellow snowball is a bad deed, so it also says what it did to
// the thrower's aura.
func SnowballThrown(recipient string, kind core.SnowballType, aura app.AuraEffect) string {
	thrown := fmt.Sprintf("You have thrown a %s %s at %s. 🥶", SnowballEmoji(kind), snowballName(kind), recipient)
	if kind != core.YellowSnowball {
		return thrown
	}
	switch aura {
	case app.AuraRepeated:
		return thrown + " Your aura did not change: it already counted a bad deed on them in the last 24 hours."
	case app.AuraLimited:
		return thrown + " Your aura did not change: it already moved as much as it can today."
	}
	return thrown + " Your 😈 bad deeds are increasing. Beware!"
}

// SnowballReceived takes the recipient's mention or name, which the adapter formats.
func SnowballReceived(recipient, sender string, kind core.SnowballType) string {
	return fmt.Sprintf("%s❕  %s has thrown a %s %s at you. 🥶", recipient, sender, SnowballEmoji(kind), snowballName(kind))
}

func SnowballEmoji(kind core.SnowballType) string {
	if kind == core.YellowSnowball {
		return "🟡"
	}
	return "❄️"
}

func snowballName(kind core.SnowballType) string {
	if kind == core.YellowSnowball {
		return "yellow snowball"
	}
	return "snowball"
}

func SnowballRejection(err error) string {
	switch {
	case errors.Is(err, app.ErrInvalidRecipient):
		return "Choose another player in this server."
	case errors.Is(err, core.ErrSnowballType):
		return "Choose a normal or yellow snowball."
	case errors.Is(err, core.ErrInsufficientSnowball):
		return "You don't have a Snowball to throw."
	case errors.Is(err, core.ErrInsufficientYellowSnowball):
		return "You don't have a Yellow Snowball to throw."
	case errors.Is(err, core.ErrSnowballCapacity):
		return "The recipient's snowball inventory is full."
	default:
		return ""
	}
}
