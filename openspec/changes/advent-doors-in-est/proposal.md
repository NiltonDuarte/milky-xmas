# Advent doors in EST

## Why

The Advent doors opened at midnight UTC, which is the evening before in the Americas. The community asked for the calendar to follow Eastern Standard Time.

## What Changes

- A door opens at 00:00 EST (UTC-5, 05:00 UTC) on its December date, and the calendar closes at the end of December 24 EST. The offset is fixed at UTC-5, with no daylight saving time.
- The calendar title, the locked and closed messages, `/guide`, and `/mod-guide` say EST.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `advent-calendar`: the day changes at midnight EST.

## Impact

The shared core, so both adapters. Doors already opened stay opened. The year under which openings are stored follows the same clock. The aura's daily limit and the tree keep UTC.
