# Neutral daily claim, Advent until the event ends, and guide fixes

## Why

The lists' perks start at +25 and −25, but the daily claim gave Coal to everyone at 0 or below, so a neutral player near zero was treated as naughty. The Advent calendar closed on December 24 although the event runs into January. Some guide texts were unclear.

## What Changes

- **Neutral daily claim:** from −24 to +24, `/daily claim` gives only one gift, of the drawn rarity, or 1 Coal instead. The gift chance is 50% at aura 0 and grows by 2 points for each point away from 0, toward either list (98% at ±24). The Naughty list keeps its 🟡 and gets the daily Coal; the Nice list keeps its 1 to 10 gifts and extra gift.
- **Watering:** it raises the aura everywhere but on the Naughty list (it was only from 0 up).
- **Advent:** missed doors can be opened until the event ends (the tree's `event_end`, January 4, 2027 at 20:00 EST). In January the calendar is still the December one. Opened doors can be read again any time. Without an end in the same season, the calendar still closes when December 24 ends.
- **Guide:** "Snowball war" is "Snowball Fight"; the yellow snowball line says it is a fight against the Grinch; the Grinch rewards say "🎁 Gifts based on your final points"; the watering line says it gives +1 aura unless you are on the Naughty list; a Neutral section shows the daily draw; the Naughty list shows its daily Coal. `/mod-guide`, `/stats`, and the README match.

## Capabilities

### New Capabilities

- `neutral-daily`: the neutral player's daily bonus.
- `advent-until-event-end`: when Advent doors can be opened.

### Modified Capabilities

None.

## Impact

The shared core and use cases, so both adapters. Test bot only until the developer approves a deploy.
