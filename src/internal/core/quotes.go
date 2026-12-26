package core

import (
	"slices"
	"time"
)

// QuoteRules say how much channel activity brings a Christmas quote.
type QuoteRules struct {
	// RandomEventsEnd is when quotes stop. A zero time never stops them.
	RandomEventsEnd time.Time
	// EveryMessages is how many player messages a channel needs for a quote.
	EveryMessages int
	// MinInterval is the shortest time between two quotes in one channel.
	MinInterval time.Duration
}

// DefaultQuoteRules returns the numbers used without a tuning file.
func DefaultQuoteRules() QuoteRules {
	return QuoteRules{EveryMessages: 3, MinInterval: 3 * time.Hour}
}

// QuoteActivity is what a channel did since its last quote.
type QuoteActivity struct {
	Messages  int
	LastQuote time.Time
}

// Observe counts one message and reports whether it brings a quote.
func (rules QuoteRules) Observe(activity QuoteActivity, now time.Time) (QuoteActivity, bool) {
	if !RandomEventsOpen(rules.RandomEventsEnd, now) {
		return activity, false
	}
	activity.Messages++
	tooSoon := !activity.LastQuote.IsZero() && now.Sub(activity.LastQuote) < rules.MinInterval
	if activity.Messages < rules.EveryMessages || tooSoon {
		return activity, false
	}
	return QuoteActivity{LastQuote: now}, true
}

// DrawQuote picks the next quote among those left in the round, starting a new round of total
// quotes when none are left. The last quote shown is never picked twice in a row. The roll is
// any non-negative uniform number.
func DrawQuote(left []int, last, total, roll int) (picked int, rest []int) {
	rest = slices.Clone(left)
	if len(rest) == 0 {
		for i := range total {
			rest = append(rest, i)
		}
	}
	candidates := slices.DeleteFunc(slices.Clone(rest), func(i int) bool { return i == last })
	if len(candidates) == 0 {
		candidates = rest
	}
	picked = candidates[roll%len(candidates)]
	return picked, slices.DeleteFunc(rest, func(i int) bool { return i == picked })
}

// Quote is a Christmas quote or verse. Text may have several lines. Author or Work may be empty.
type Quote struct {
	Text   string
	Author string
	Work   string
}

// ChristmasQuotes are the quotes the bot shows. A line from a book or poem names its author and
// work; a film line names only the film. Longer texts must be in the public domain, because the
// repository is public.
func ChristmasQuotes() []Quote {
	const (
		dickens, carol = "Charles Dickens", "A Christmas Carol"
		moore, visit   = "Clement Clarke Moore", "A Visit from St. Nicholas"
		longfellow     = "Henry Wadsworth Longfellow"
		bells          = "Christmas Bells"
		rossetti       = "Christina Rossetti"
		midwinter      = "In the Bleak Midwinter"
	)
	return []Quote{
		{"I will honour Christmas in my heart, and try to keep it all the year.", dickens, carol},
		{"God bless us, every one!", dickens, carol},
		{"I have always thought of Christmas time … as a good time;\na kind, forgiving, charitable, pleasant time.", dickens, carol},
		{"It is good to be children sometimes, and never better than at Christmas.", dickens, carol},
		{"Happy, happy Christmas, that can win us back to the delusions of our childish days.", dickens, "The Pickwick Papers"},
		{"'Twas the night before Christmas, when all through the house\nNot a creature was stirring, not even a mouse;\nThe stockings were hung by the chimney with care,\nIn hopes that St. Nicholas soon would be there.", moore, visit},
		{"The children were nestled all snug in their beds,\nWhile visions of sugar-plums danced in their heads.", moore, visit},
		{"But I heard him exclaim, ere he drove out of sight,\n\"Happy Christmas to all, and to all a good night!\"", moore, visit},
		{"I heard the bells on Christmas Day\nTheir old, familiar carols play,\nAnd wild and sweet\nThe words repeat\nOf peace on earth, good-will to men!", longfellow, bells},
		{"Then pealed the bells more loud and deep:\n\"God is not dead, nor doth He sleep;\nThe Wrong shall fail,\nThe Right prevail,\nWith peace on earth, good-will to men.\"", longfellow, bells},
		{"In the bleak mid-winter\nFrosty wind made moan,\nEarth stood hard as iron,\nWater like a stone.", rossetti, midwinter},
		{"What can I give Him,\nPoor as I am?\nIf I were a shepherd\nI would bring a lamb;\nIf I were a Wise Man\nI would do my part;\nYet what I can I give Him:\nGive my heart.", rossetti, midwinter},
		{"Heap on more wood! the wind is chill;\nBut let it whistle as it will,\nWe'll keep our Christmas merry still.", "Walter Scott", "Marmion"},
		{"The time draws near the birth of Christ:\nThe moon is hid; the night is still;\nThe Christmas bells from hill to hill\nAnswer each other in the mist.", "Alfred Tennyson", "In Memoriam"},
		{"\"Christmas won't be Christmas without any presents,\"\ngrumbled Jo, lying on the rug.", "Louisa May Alcott", "Little Women"},
		{"Yes, Virginia, there is a Santa Claus. He exists as certainly as love and generosity and devotion exist.", "Francis P. Church", "The Sun, 1897"},
		{"The magi, as you know, were wise men, wonderfully wise men, who brought gifts to the Babe in the manger.\nThey invented the art of giving Christmas presents.", "O. Henry", "The Gift of the Magi"},
		// Short film and television lines the team chose; they are not in the public domain.
		{"The best way to spread Christmas cheer is singing loud for all to hear.", "", "Elf"},
		{"Merry Christmas, ya filthy animal.", "", "Home Alone 2"},
		{"Maybe Christmas, perhaps, means a little bit more.", "", "The Grinch"},
		{"Santa! I know him!", "", "Elf"},
		{"Every time a bell rings, an angel gets his wings.", "", "It’s a Wonderful Life"},
		{"The first gift of Christmas!", "", "The Polar Express"},
		{"Christmas isn’t just a day, it’s a frame of mind.", "", "Miracle on 34th Street"},
		{"Seeing isn’t believing. Believing is seeing.", "", "The Santa Clause"},
		{"We’re going to have the hap-hap-happiest Christmas.", "", "Christmas Vacation"},
		{"Santa Claus? The Santa Claus?", "", "The Santa Clause"},
		{"It’s Christmas Eve. It’s the one night of the year when we all act a little nicer.", "", "Scrooged"},
		{"You’ll shoot your eye out!", "", "A Christmas Story"},
		{"We elves try to stick to the four main food groups.", "", "Elf"},
		{"What if Christmas, he thought, doesn’t come from a store?", "", "The Grinch"},
		{"Christmas is just about my favorite time.", "", "The Muppet Christmas Carol"},
		{"That’s what Christmas is all about, Charlie Brown.", "", "A Charlie Brown Christmas"},
		{"Put that cookie down! Now!", "", "Jingle All the Way"},
		{"You smell like beef and cheese. You don’t smell like Santa.", "", "Elf"},
		{"Bah! Humbug!", "", "A Christmas Carol"},
		{"It’s Christmas. It’s the time to be with the people you love.", "", "Love Actually"},
		{"Nobody’s leaving. Nobody’s walking out on this fun, old-fashioned family Christmas.", "", "Christmas Vacation"},
		{"The bell still rings for me, as it does for all who truly believe.", "", "The Polar Express"},
		{"Christmas was on its way. Lovely, glorious, beautiful Christmas.", "", "A Christmas Story"},
		{"I’m a cotton-headed ninny muggins.", "", "Elf"},
		{"Merry Christmas, you wonderful old Building and Loan!", "", "It’s a Wonderful Life"},
		{"A toy is never truly happy until it is loved by a child.", "", "Rudolph the Red-Nosed Reindeer"},
		{"Christmas Day will always be, just as long as we have we.", "", "How the Grinch Stole Christmas"},
		{"Just because you can’t see something, doesn’t mean it doesn’t exist.", "", "The Santa Clause"},
		{"Isn’t there anyone who knows what Christmas is all about?", "", "A Charlie Brown Christmas"},
		{"This is extremely important. Will you please tell Santa that instead of presents this year, I just want my family back?", "", "Home Alone"},
		{"It’s Christmas Eve and we are going to go celebrate being young and being alive.", "", "The Holiday"},
		{"Christmas is a time when people of all religions come together to worship Jesus Christ.", "", "The Simpsons Christmas special"},
		{"Now I have a machine gun. Ho-ho-ho.", "", "Die Hard"},
		{"Christmas is a time for miracles.", "", "Die Hard"},
		{"Sometimes the most real things in the world are the things we can’t see.", "", "The Polar Express"},
		{"You can mess with a lot of things, but you can’t mess with kids on Christmas.", "", "Home Alone 2"},
		{"Faith is believing in things when common sense tells you not to.", "", "Miracle on 34th Street"},
		{"It’s not what’s under the Christmas tree that matters, it’s who’s around it.", "Commonly attributed to A Charlie Brown Christmas", ""},
		{"Christmas isn’t a season. It’s a feeling.", "Christmas saying", ""},
		{"Can we take a direct flight back to reality, or do we have to change planes in Denver?", "", "The Santa Clause"},
		{"Christmas is coming, but I’m not happy.", "", "A Charlie Brown Christmas"},
		{"Santa’s coming to town!", "", "Elf"},
		{"We’re your worst nightmare. Elves with attitude.", "", "The Santa Clause"},
		{"You have such a pretty face. You should be on a Christmas card.", "", "Elf"},
		{"It’s Christmas Eve, and you’re not even a little bit excited?", "", "The Polar Express"},
		{"And what happened then? Well, in Whoville they say that the Grinch’s small heart grew three sizes that day.", "", "The Grinch"},
		{"Merry Christmas to all, and to all a good night!", "", "The Santa Clause"},
	}
}
