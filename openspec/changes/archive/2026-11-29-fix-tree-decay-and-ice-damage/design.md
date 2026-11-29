# Design

## Context

`core.Tree` stores the level and `Since`, the time from which whole decay intervals are counted. `At` already moves `Since` forward by whole intervals and keeps the remainder, but `Water` then sets `Since` to now and throws the remainder away. `TreeMaxLevel` (100) is both the cap and the level of the "full and alive" stage, and the bar in `gifttext` uses `10 - level/10` white squares, which panics above 109%.

`GrinchRules.hitDamage` derives the ☃️ damage from the hits a phase needs. 🧊 is that damage times `AttackHeavyDamage / AttackDamage`, so the two fixed numbers only matter as a ratio while `grinch.hits` is in use.

All rules stay in the core. The shared use cases and both adapters keep their flow, including `/water` acknowledging before any work.

## Goals / Non-Goals

**Goals:**

- One steady decay clock per tree, and a reserve above the alive level.
- 🧊 at 20% over ☃️ for every group size, despite the integer rounding.

**Non-Goals:**

- Changing decay, watering points, wait, or `grinch.hits`.
- Making the cap or the alive level tunable.
- Changing the reported `+2%` of a watering that is cut by the cap; it reports the usual points today as well.
- Changing how the attack board is drawn.

## Decisions

- **Drop `next.Since = now` in `Water`.** `At` already sets `Since` for a new tree, a dry tree, and after whole intervals, so nothing else is needed. The alternative, a separate decay timestamp, adds stored state for no gain.
- **Split the constant.** `TreeFullLevel` (100) decides the alive stage and the bar, and `TreeMaxLevel` (110) decides the cap, the refusal, and the tuning ranges. Both stay structural. Picture stages below 100% do not move.
- **Cap the bar at ten squares.** An eleventh square would make the line wrap differently and the percentage already shows the reserve.
- **Keep the key `heavy_damage` and set it to 8.01.** 6.67 × 1.2 is 8.004, but 8.00 rounds down to only 18–19% more for five or more players, because damage is counted in hundredths and rounded down. 8.01 gives the intended damage at every usual group size (see `report.md`). A `heavy_bonus_percent` key would be clearer, but removing `heavy_damage` would stop bots whose tuning file sets it.
- **Reading of "20% stronger".** 🧊 deals 20% more than ☃️, not 20% more than its own old damage (which would be 26% more than ☃️).
- **Keep `grinch.hits.minimum` at 15.** Solo play is meant to be harder. The comment in `tuning.yaml` will say that it only affects a lone player.

## Risks / Trade-offs

- [The tree now loses 24% a day, and twelve neutral waterings a day only hold it level] → `decay_interval` and `water_points` are tunable without a code change.
- [The board does not change during the attack phase, so a group can press 🧊 only, and the phase ends in about one sixth fewer hits] → Accepted as the reward for choosing 🧊. It also means fewer counterattacks in that phase.
- [Eight neutral players deal 0.75 with 🧊 against 0.63, which is 19%] → A hundredth of HP is the smallest damage.
- [A deployed tuning file may still set 7] → The migration steps check it.

## Migration Plan

1. Check the file behind `MILKY_TUNING_CONFIG` in production: set `grinch.attack.heavy_damage` to 8.01 or remove it.
2. Deploy and restart. Stored trees keep their level, and their clock continues from the last watering. There is no burst of lost water.
3. To roll back, deploy the previous version. A tree above 100% still reads, but at exactly 110% the old bar would panic. Wait for the level to be below 110% first.
