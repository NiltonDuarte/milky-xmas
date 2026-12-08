# Open several gifts at once

## Why

Players hold many gifts and had to run `/open gift` once for each.

## What Changes

- `/open gift` takes an optional `quantity` from 1 to 50.
- Several gifts get one private reply that adds up what was found. When quotes come out, one is shown with their count, so the reply stays short.

## Capabilities

### New Capabilities

- `open-several-gifts`: opening more than one gift in a command.

### Modified Capabilities

None.

## Impact

The open rule and use case, the command in both adapters, help, guides and docs. The rarity odds do not change.
