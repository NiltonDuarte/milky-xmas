# Grinch gifts go to the stocking

## Why

In the final attack, 🎁 gave 1 to 5 "gift points" that only counted on the fight's gift leaderboard. The bot said "You earned 3 gift points!" and "took back 3 gift points", so players expected gifts in their stocking and found none.

## What Changes

- Each 🎁 pick puts 1 Normal gift in the player's stocking, in the same save as the pick. The range is `grinch.final_attack.gift_points` in the tuning, now 1 to 1.
- The reply, the Grinch's text area, the final-row hint, `/guide`, `/mod-guide`, and the docs say Normal gifts.
- The gift leaderboard counts the gifts taken.
- New fights are marked as paying gifts into the stocking, so earlier fights can be told apart.

## Capabilities

### New Capabilities

- `grinch-gift-rewards`: what a 🎁 pick gives.

### Modified Capabilities

None.

## Impact

The shared core and use case, so both adapters. Fights that ended before the change paid nothing; a later backfill can tell them apart by the new mark.
