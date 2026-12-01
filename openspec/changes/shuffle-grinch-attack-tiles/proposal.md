# Shuffle the attack tiles

## Why

In the attack phase the 🧊 and ☃️ tiles stayed where they were for the whole phase. A player could click the same 🧊 button every time, so the stronger tile was never a choice.

## What Changes

- After every accepted attack that keeps the phase going, the eight tiles are drawn again, as in the defense phase.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `grinch-ice-attack`: the tiles move after each hit.

## Impact

The shared core, so both adapters. A click made on a board that has just changed is applied to the tile now at that position. The damage numbers do not change.
