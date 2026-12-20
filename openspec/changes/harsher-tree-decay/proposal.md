# Harsher tree decay

## Why

The tree has stayed between 104% and 110% since December 3. It loses a fixed 1% every hour, and the server waters it about 13 times a day (2% or 3% each), so a few players keep it full with little effort. Watering should take the whole server.

## What Changes

- **Loss by level:** every decay interval (one hour) the tree loses 3% of its current water, rounded down, and at least 1% as now. That is 3% an hour from 100% up, 2% from 67% to 99%, and 1% below 67%. A watering still does not delay the loss, and a dry tree still loses nothing.
- **Shorter reserve:** a tree at 110% that nobody waters drops below 100% after four hours instead of eleven.
- **Tuning:** a new `tree.decay_percent` (default 10 since December 21, first 3; from 0 to 100). At 0 the tree loses a fixed 1% per interval, the current rule.
- **Texts:** the `/water` reply, `/guide`, `/mod-guide`, the README, `tuning.yaml`, `CHANGELOG.md`, and the "Updates & Known issues" topic describe the new loss. The changelog and updates topic give only an in-story reason: a cold front, frost, heavy snow on the branches, and the Grinch sneaking out at night to drain the tree. The exact numbers are in the guides.

## Expected effect

From the daily backups, about 13 waterings a day. With this rule and that activity the tree settles around 60% (between about 45% and 75%). About 30 waterings a day keep it at 100% or more roughly half the time. The numbers come from a simulation with even watering and 2% per watering.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `tree-water-reserve`: the loss depends on the level, the reserve lasts three hours, a tuning range, and the guides describe the loss.

## Impact

The shared core (`core.Tree.At`, `TreeRules`, tuning validation), the tuning file adapter, and the texts, so both adapters. No data migration: the stored tree keeps its level and loss time, and the new rule applies from the first loss after the deploy. Deploying restarts the production bot, so it goes out only when the developer presses Deploy.
