# Design

> **Postponed to next year (decided 2026-12-14).** For this event the snowman items come only from opened gifts. Nothing here is implemented. Revisit before the next event.

## Decided with the developer

- A trade moves the item: the giver loses it. Nobody gets a copy.
- An offer is a swap and a sale in one flow: each side is an optional item and optional Snowballs.
- The shop sells an unfound item for one price, 30 normal Snowballs, set in `snowman.shop_price`.

## Chosen, awaiting the developer's confirmation

- The offer is posted in the channel where `/snowman trade` was used, mentioning the receiver, with Accept and Decline buttons only the receiver can use and a Cancel button for the offerer. The offerer's choices are made privately first and the public message appears when they press Send.
- An offer expires after 24 hours (`snowman.offer_ttl`) and a player may have 3 open offers (`snowman.max_offers`). One side may offer at most 50 Snowballs.
- Plain items (coal eyes, carrot, stones, branches, coal buttons, snow) and the list hats (angel horns, little horns) cannot be traded or bought. Everyone has the plain ones; the hats follow the Nice and Naughty list.
- Only normal Snowballs count, like the build price. Yellow Snowballs do not.
- An item received is not put on the snowman: the player chooses it in the builder.
- Snowballs for the shop are not given to anyone; they leave the game like the build price does.

## Context

Found items are a set in `snowman_items` (`INSERT OR IGNORE`), so an item exists once per player and there is no stock. The set is saved in the same transaction as the opened gifts. `snowman.unlock_all` (test only) makes every item usable, so on the test bot the shop and trades are tried with it off. The build price, Snowballs and the player history already exist.

## Decisions

### Offers are stored

The offer is a row (`snowman_offers`: id, server, from, to, item and Snowballs given, item and Snowballs asked, channel, message, status, created and expiry times). A stateless offer carried in component IDs would let a Snowballs-only offer be accepted twice, so the status is the only guard against that. The component IDs carry the offer id: `snowman:offer:accept:<id>`, `decline`, `cancel`. A restart keeps open offers. A closed offer is edited into its result and its buttons are removed; an expired one is closed when someone presses it, not by a timer.

### One transaction

Accepting runs in the store in one transaction: reload the offer, check it is open and not expired, check the giver still has the item, the receiver does not, and both have the Snowballs; then remove the item from the giver's `snowman_items`, clear that part to `none` in the giver's snowman if it wore it, add the item to the receiver, move the Snowballs, write both history rows and close the offer. The checks are pure functions in the core (`core.CheckSnowmanTrade`) that take both players' items and Snowballs and return a typed error; the shell only loads, calls and saves, as with a build.

### Buying

`core.CheckSnowmanPurchase` takes the player's items and Snowballs and the item and returns the new items and Snowballs or a typed error. The store adds the item and charges in the same transaction as a history row.

### Discord

`/snowman trade user:<player>` is one private Components V2 message with four menus (the item I give from my found items, the Snowballs I give, the item I ask from the player's found items that I lack, the Snowballs I ask) and a Send button. The choices travel in the component IDs like the builder's draft, so a restart does not lose them. The asked-item menu lists the other player's items, which is public enough in this game because `/snowman view` already shows what they wear; a locked item is not shown to the asker, only what they could actually receive. Menus hold 25 options at most, so the menus are split by part when a list is longer (the 28 items span seven parts, at most 5 each).

`/snowman shop` is one private message with a menu per part listing the unfound items with their emoji, the price and the player's Snowballs, then a Buy button after a choice.

Every handler acknowledges before any work, replies privately where the result is for one player, and ends the deferred reply on every path.

### Local chat

`snowman trade <player> give=<item> ask=<item> pay=<n> get=<n>`, `snowman offers`, `snowman accept <id>`, `snowman decline <id>`, `snowman cancel <id>`, `snowman shop` and `snowman buy <item>`. Each calls the same use cases.

## Risks / Trade-offs

- Trading can drain a player's snowman by mistake → the Send preview and the Accept message show exactly what moves, and the item leaves the snowman only part by part.
- Players can sell items to alts or be pressured → the history keeps who gave what, and mods can read it; no limit beyond the open offers and the 50 Snowballs cap.
- The 30-Snowball price may undercut trading (and the 5-Snowball build price) → it is a tuning number, to be adjusted after watching how players use it; Yellow Snowballs stay out so the Yellow economy is unaffected.
- A player with the shop price and free time can find everything → that is the intent, and it costs 28 × 30 = 840 Snowballs.

## Migration Plan

A new table and the new commands; no existing data changes. `/snowman` gains two subcommands (registered at each start). `add-snowman-builder` must be archived first or together. Deploy between Grinch fights after the developer's approval.

## Open Questions

- The shop price may later vary by rarity; the code takes one price per item so a map can replace the single number without changing the offers.
