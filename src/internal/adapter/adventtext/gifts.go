package adventtext

import "github.com/NiltonDuarte/milky-xmas/src/internal/core"

// Gift is one door's surprise. Which door holds which gift differs per player.
type Gift struct {
	// Name is the gift as it reads after "You received".
	Name string
	// Picture is the file name of the gift's picture, which the Discord adapter embeds.
	Picture string
}

var gifts = [core.AdventDays]Gift{
	{"a Razor Scooter", "razor.jpg"},
	{"a Skip-It", "skip-it.jpg"},
	{"Slap Bracelets", "slap-bracelets.jpg"},
	{"a Super Soaker", "super-soaker.jpg"},
	{"a Nintendo DS", "nintendo-ds.jpg"},
	{"a Tamagotchi", "tamagotchi.jpg"},
	{"a Teddy Ruxpin", "teddy-ruxpin.jpg"},
	{"a Tickle Me Elmo", "tickle-me-elmo.jpg"},
	{"a Teenage Mutant Ninja Turtle", "tmnt.jpg"},
	{"a Transformer", "transformer.jpg"},
	{"a TY Beanie Baby", "ty.jpg"},
	{"a Webkinz", "webkinz.jpg"},
	{"a Cabbage Patch Kid", "cabbage-patch-kid.jpg"},
	{"a Care Bear", "care-bear.jpg"},
	{"a Furby", "furby.jpg"},
	{"a Game Boy", "game-boy.jpg"},
	{"a Masters of the Universe figure", "masters-of-the-universe.jpg"},
	{"a My Little Pony", "my-little-pony.jpg"},
	{"an NES", "nes.jpg"},
	{"a Beyblade", "beyblade.jpg"},
	{"a Bop It", "bop-it.jpg"},
	{"Pokémon Cards", "pokemon-cards.jpg"},
	{"a Polly Pocket", "polly-pocket.jpg"},
	{"a Bratz doll", "bratz.jpg"},
}

// GiftFor returns the gift numbered item, from 0 to core.AdventDays-1.
func GiftFor(item int) (Gift, bool) {
	if item < 0 || item >= len(gifts) {
		return Gift{}, false
	}
	return gifts[item], true
}
