# Proposal

## Why

Every watering restarts the tree's decay timer, so a tree watered more than once an hour never loses water. Once that is fixed, a tree capped at 100% could not stay alive for a full hour. In the Grinch fight, 🧊 hits only about 5% harder than ☃️, and the tuning file does not say which damage numbers are in use.

## What Changes

- Watering no longer delays the tree's water loss: it loses 1% per `tree.decay_interval` however often it is watered.
- The tree can hold up to 110% water. It is still full and alive from 100%, so a tree at 110% stays alive for 10 hours and a little more without water. `/water` is refused only at 110%.
- 🧊 deals 20% more damage than ☃️ (`grinch.attack.heavy_damage` from 7 to 8.01), instead of about 5%.
- `tuning.yaml` describes which fight damages are in use, what `heavy_damage` does, and that the Nice list has advantages and disadvantages (34% HP per hit is intended).
- The fight documents lose their outdated six-hit, one-minute, and fixed-damage numbers.
- `report.md` in this change lists every number before and after.

Unchanged on purpose: solo players still need 15 hits per attack phase (`grinch.hits.minimum: 15`). The fight is a group activity and should be harder alone.

## Capabilities

### New Capabilities

- `tree-water-reserve`: how the tree loses water, and the reserve above 100% that keeps it alive for longer.
- `grinch-ice-attack`: how much harder 🧊 hits than ☃️.

### Modified Capabilities

None. The earlier tree and fight changes are not archived yet. These requirements replace the following parts of them:

- `add-christmas-tree`: water falling "since it was last updated", the 100% cap, and the refusal at 100%.
- `reward-tree-watering`: the refusal at 100%.
- `add-grinch-encounter`: 🧊 dealing 1.05 times the base damage.

## Impact

- Core: `src/internal/core/tree.go`, the defaults and ranges in `src/internal/core/tuning.go`.
- Rendering shared by Discord and the local chat: the water bar and guides in `src/internal/adapter/gifttext`. The current bar cannot draw a level above 100%.
- Configuration and documents: `tuning.yaml`, `README.md`, `docs/grinch-fight-guide.md`, `docs/grinch-fight-numbers.md`.
- No stored data changes. A deployed tuning file that sets `heavy_damage: 7` keeps the old damage until it is edited.
