# Grinch gifts go to the stocking

## Why

In the final attack, 🎁 gave 1 to 5 "gift points" that only counted on the fight's gift leaderboard. The bot said "You earned 3 gift points!" and "took back 3 gift points", so players expected gifts in their stocking and found none.

## What Changes

- Each 🎁 pick still draws 1 to 5 points (`grinch.final_attack.gift_points`), and now puts a gift in the player's stocking in the same save as the pick: 1–2 points a Normal gift, 3–4 a Rare gift, 5 an Epic gift. The points still count on the gift leaderboard.
- The reply, the Grinch's text area, the final-row hint, `/guide`, `/mod-guide`, and the docs name the gift.
- New fights are marked as paying gifts into the stocking.
- Once per server, when the bot starts, the finished fights without the mark are paid. Only each player's total points of a fight were kept, so every 3 points of a fight pay a Rare gift (the value of an average pick) and the rest Normal gifts. The payment is recorded in the player history as `grinch_backfill`.

## Capabilities

### New Capabilities

- `grinch-gift-rewards`: what a 🎁 pick gives.

### Modified Capabilities

None.

## Impact

The shared core and use case, so both adapters. For one day (from 091be1b), 🎁 paid 1 Normal gift per pick; those fights carry the mark and are not paid again. The backfill needs no access to the VM: it runs in the bot.
