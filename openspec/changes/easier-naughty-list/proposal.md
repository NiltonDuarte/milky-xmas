# Easier Naughty list

## Why

On December 8 no player was on the Naughty list. Coal and Yellow Snowballs are hard to get, and the daily claim gives less Coal the closer a neutral player gets to the list.

## What Changes

- A neutral player's chance of Coal on `/daily claim` rises toward the Naughty list, from 50% at 0 to 90% at −24. The good side is unchanged. This replaces the "toward either list" part of `neutral-daily-and-guide-fixes`.

- A Normal gift can hold a Yellow Snowball: Snowball, Coal, Yellow Snowball, or quote, 25% each.

- A Yellow Snowball throw warns the thrower about their bad deeds.

## Capabilities

### New Capabilities

- `naughty-path`: where the items for bad deeds come from and what a throw says.

### Modified Capabilities

None.

## Impact

Aura rules in the core, gift surprises, guides, daily claim and throw texts. Stored auras do not change. Coal and Yellow Snowballs stay at 5 points: 10 was tried on the test server and judged too much.
