# Report of the changes

Status: **implemented** on November 29, 2026. The developer confirmed the Discord acceptance and the review.

## Summary

| What | Before | After |
| --- | --- | --- |
| Water loss | Restarts at every watering | 1% every hour, whatever the waterings |
| Most water the tree holds | 100% | 110% |
| Full and alive | 100% | 100% to 110% |
| Alive without water, from the maximum | 1 hour | 10 to 11 hours: 99% at the eleventh loss |
| `/water` refused at | 100% | 110% |
| 🧊 compared with ☃️ | about 5% more | 20% more |
| `grinch.attack.heavy_damage` | 7 | 8.01 |
| Solo hits per attack phase (`grinch.hits.minimum`) | 15 | 15, kept on purpose |
| Nice list HP loss per hit | 34% | 34%, now described as intended |

## Tree

Before, a tree watered more than once an hour never lost water. Now it loses 24% a day, however often it is watered.

- A neutral player adds 2%, so **12 waterings a day** hold the level. For Nice players it is 8, and for Naughty players 24.
- From 100%, five neutral waterings fill the reserve to 110%.
- The reserve covers 10 hours, so a server can sleep and still find the tree alive.

## Fight damage

### Which numbers are in use

| Key | With `grinch.hits` above zero (default) | With both `grinch.hits` at zero |
| --- | --- | --- |
| `snowballs.damage` | Not used | HP per hit |
| `attack.damage` | Only as the base of the 🧊 ratio | HP per ☃️ |
| `attack.heavy_damage` | Only as the 🧊 ratio: `heavy_damage ÷ attack.damage` | HP per 🧊 |
| `final_attack.hit_damage` | Not used | HP per ⚔️ |

By default the damage of a hit is the HP of the phase divided by the hits it needs: 8 per player, at least 15.

### Attack phase, 45% to 5%, neutral players

| Players | ☃️ HP per hit | Hits, ☃️ only | 🧊 before | Hits before, 🧊 only | 🧊 after | Hits after, 🧊 only |
| --- | --- | --- | --- | --- | --- | --- |
| 1 | 2.67 | 15 | 2.8 | 15 | 3.2 | 13 |
| 2 | 2.5 | 16 | 2.62 | 16 | 3 | 14 |
| 3 | 1.67 | 24 | 1.75 | 23 | 2 | 20 |
| 5 | 1 | 40 | 1.04 | 39 | 1.2 | 34 |
| 8 | 0.63 | 64 | 0.66 | 61 | 0.75 | 54 |
| 10 | 0.5 | 80 | 0.52 | 77 | 0.6 | 67 |

Before, 🧊 saved no hit at all to one or two players. After, it saves about one hit in six. Only this phase changes.

## Descriptions

- `tuning.yaml`: the Nice list has advantages and disadvantages. The 34% HP loss is the price of 20% more damage and also applies to counterattacks.
- `tuning.yaml`: each fight damage says when it applies, and `hits.minimum` says that it only affects a lone player.
- `docs/grinch-fight-guide.md` and `docs/grinch-fight-numbers.md`: the six-hit, one-minute, and fixed-damage numbers are replaced with the current ones, together with the defenses needed, the HP cost of a miss, counterattacks, and revivals.
- `README.md`, `/guide`, and `/mod-guide`: the tree is alive from 100% and holds up to 110%.

## Before deploying

Check the production tuning file. If it sets `heavy_damage: 7`, that value wins over the new default.

## Evidence

Automated checks, November 29, 2026: `go fmt ./...`, `go vet ./...`, `go test -race -count=1 ./...`, and `openspec validate fix-tree-decay-and-ice-damage --strict` all pass. The table of 🧊 and ☃️ damage and hits is `TestGrinchIceHitsHarder`, and the tree rules are `TestTreeWateringDoesNotDelayDecay` and `TestTreeReserve`.

Local chat, November 29, 2026, with `tree: {start_level: 108, decay_interval: 2s, water_cooldown: 0s}`, `grinch.registration.early_start_players: 1`, and `grinch.counterattack_percent: 0`. It ran on another port because 8080 was in use.

| Step | Expected | Observed |
| --- | --- | --- |
| `/water` at 108% | 110%, ten blue squares, alive | As expected |
| `/water` at 110% | `🎄 The tree is fully watered. Try again later!` | As expected |
| `/stats server` at 110% | Ten squares and 110% | As expected |
| `/stats server` after ten intervals | 100% | 100% |
| `/water` then | 102%, alive | As expected |
| `/stats server` 29 seconds after 110%, without water | 96%: 14 losses | 96% |
| `/guide tree` and `/mod-guide world` | Alive from 100%, limit 110% | As expected |
| `/grinch hit` on each tile of the attack phase, alone | 🧊 3.2 and ☃️ 2.67 HP | 3.2 on the four 🧊, 2.67 on the four ☃️ |

The developer confirmed on November 29, 2026 that the Discord test server steps of task 4.4 and the reviewer pass of task 4.5 were done. Their detailed results were not recorded here.
