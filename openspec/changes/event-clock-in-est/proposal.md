# Event clock in EST

## Why

The Advent doors moved to Eastern Standard Time, but the aura's daily limit still started over at midnight UTC and the tree's end was worded in UTC. The community wants every time of the event on EST.

## What Changes

- The aura's daily limit starts over at 00:00 EST (UTC-5, fixed all year).
- The texts say EST: the aura limit in `/guide` and `/mod-guide`, and the tree's end time, shown in EST (January 4, 2027 at 20:00 EST, the same moment as before).
- The notes in `tuning.yaml` and the README say EST.

## Capabilities

### New Capabilities

- `event-clock`: which clock the event's days and times use.

### Modified Capabilities

None.

## Impact

The shared core. Rolling waits (24-hour daily claim, hourly watering, drop and fight timers) are not calendar days and do not change. The saved day of an aura limit is a date: on the first move after the update the allowance may start over once. The tree's end keeps its instant; only its wording changes.
