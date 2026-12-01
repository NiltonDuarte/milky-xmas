# Fewer Random Active Drops

## Why

At 1 in 20 messages with no pause, drops came too often in a lively chat.

## What Changes

- The chance is 1 in 50 messages.
- A channel waits at least 15 minutes between two Random Active Drops. Both numbers are in `tuning.yaml`.

## Capabilities

### New Capabilities

- `random-drop-limit`: how often a Random Active Drop may appear.

### Modified Capabilities

None.

## Impact

Drop tuning and the shared drop service. Gift Rain is unchanged. The last drop time is kept in memory, so a restart forgets it.
