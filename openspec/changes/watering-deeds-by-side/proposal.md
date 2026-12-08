# Watering deeds by side

## Why

Watering is a good deed for everyone but the Naughty list, so it only ever pulls players toward good. The developer wants it to push each player further toward the side they are already on: a good player's watering is a good deed and a bad player's watering a bad deed. Players near the middle get nothing, so watering alone does not decide their side.

## What Changes

- **Deed by side:** a watering that counts moves the player's aura by `tree.water_aura` (1) toward their side, using the aura they have at that moment:
  - **+4 or more:** good deeds +1.
  - **−4 or less:** bad deeds +1 (aura −1).
  - **−3 to +3:** no deed and no aura change.
- **Tuning:** a new `aura.water_neutral` (default 3, from 0 to 49) sets the middle zone. 0 leaves only aura 0 without a deed.
- **Water power unchanged:** the Nice list still waters 3%, the Naughty list 1%, everyone else 2%.
- **Limits unchanged:** the aura stays between −50 and +50 and moves at most 15 points up and 15 down per EST day.
- **Leaderboards:** from this change on, a bad-side watering counts in Bad eggs and a middle-zone watering in neither. Earlier waterings keep counting as good deeds. Plant moms and dads still counts every watering.
- **Texts:** the watering reply shows `😈 Bad deeds +1` like `😇 Good deeds +1`. `/guide` (aura and tree topics), `/mod-guide`, the README, `tuning.yaml`, `CHANGELOG.md`, and the updates topic describe the new rule.

## Capabilities

### New Capabilities

- `watering-deeds`: which deed a watering is, by the player's side, and how it is counted.

### Modified Capabilities

None in `openspec/specs`. This replaces "Watering is a good deed" from `reward-tree-watering` and "Watering counts outside the Naughty list" from `neutral-daily-and-guide-fixes`, which are not archived yet; archive those before this one so that the newer rule wins.

## Impact

The core (aura rules, the tree's counts, statistics, tuning validation), the watering use case, and the texts, so both adapters. The stored tree gains two counts per player; old trees load with none, so their waterings stay good deeds. Every player starts at 0, so a new player gets deed points from watering only after gifts or Coal move them past ±3. Deploying restarts the production bot, so it goes out only when the developer presses Deploy.
