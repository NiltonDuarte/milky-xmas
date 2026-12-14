# Snowman trading

## Why

A snowman item is found only by opening gifts, and no item can be found twice, so a player who wants one specific item can only wait and hope. Players should be able to get the item they want from each other, or buy it with their Snowballs.

## What Changes

- A player can offer another player a trade: each side gives an optional snowman item and an optional number of Snowballs (so it can be a swap, a sale, or a purchase from the other player). The other player accepts or declines; nothing changes until they accept.
- A trade **moves** the item: the giver loses it, and it leaves their snowman if they were wearing it. The receiver gets it in their found items.
- A player can buy an item they have not found yet from a shop, for a single price of 30 normal Snowballs (`snowman.shop_price` in `tuning.yaml`).
- Only the 28 found items can be traded or sold. The six plain items and the Nice and Naughty list hats cannot.
- Every trade and purchase is recorded in the player history.

## Capabilities

### New Capabilities

- `snowman-trading`: offering, accepting and declining trades of snowman items and Snowballs, and buying an unfound item with Snowballs.

### Modified Capabilities

None. It builds on `add-snowman-builder`, which is not archived yet (its spec lives in that change), so this change should be archived after it.

## Impact

New rules in the core, a trade use case and a purchase use case, a table of offers, a `snowman_items` removal in the store, commands in both adapters (`/snowman trade`, `/snowman shop`), new tuning numbers, guides, README and changelog. It does not touch the Grinch fight or the gift economy except by spending Snowballs.
