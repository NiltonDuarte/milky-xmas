# Tasks

## 1. Tree

- [x] 1.1 Stop `Tree.Water` from restarting the decay clock. Verify with core tests for watering just before a loss, frequent waterings, a dry tree, and the event end.
- [x] 1.2 Split `TreeFullLevel` (100) from `TreeMaxLevel` (110) in the core and the tuning ranges. Verify with core tests for 100%, 109%, 110%, the ten-interval reserve, the refusal, and `tree.start_level` at 110 and 111.
- [x] 1.3 Cap the water bar at ten blue squares and keep the alive text and picture from 100% to 110%. Verify with `gifttext` and Discord tests at 100% and 110%, including the acknowledgement before the refusal at 110%.
- [x] 1.4 Verify that the decay clock and a level above 100% survive a reload with a SQLite store test, and that the local chat shows `110%` with an adapter test.
- [x] 1.5 Update the tree texts in `/guide`, `/mod-guide`, `README.md`, and the structural-limits comment of `tuning.yaml`. Verify with the guide tests and a search for stale 100% limits.

## 2. Grinch attack

- [x] 2.1 Set the default `heavy_damage` to 8.01 in the core and `tuning.yaml`. Verify with a core test of 🧊 and ☃️ damage for 1, 2, 3, 5, 8, and 10 players, the last hit, and the fifteen solo hits.
- [x] 2.2 Verify with a guide test that `/mod-guide` says about 20%, and that the defaults still equal `tuning.yaml`.

## 3. Descriptions

- [x] 3.1 Rewrite the `tuning.yaml` comments, with no value changes beyond 2.1: which damages apply only with `grinch.hits` at zero, `heavy_damage` as a ratio to `attack.damage`, `hits.minimum` as a solo rule, and the Nice list as advantages and disadvantages with 34% also applying to counterattacks. Verify that the file still parses to the defaults.
- [x] 3.2 Update `docs/grinch-fight-guide.md` and `docs/grinch-fight-numbers.md` to the current hits, damages, defenses, miss cost, revivals, and clocks. Verify each number against `tuning.yaml`.
- [x] 3.3 Update `report.md` from planned to applied, with the final numbers and evidence. Verify each number against the tests of 1 and 2.

## 4. Verification

- [x] 4.1 Run `go fmt ./...`, `go vet ./...`, `go test -race -count=1 ./...`, and `openspec validate fix-tree-decay-and-ice-damage --strict`, and record the results in `report.md`.
- [x] 4.2 Local chat: start with `tree.start_level: 108` and a short `decay_interval` and `water_cooldown`, water to 110%, see the refusal, and watch the tree stay alive down to 100%. Record the results.
- [x] 4.3 Local chat: fight to the attack phase and compare one 🧊 and one ☃️ hit. Record the results.
- [x] 4.4 Discord test server: check the box, bar, and picture at 100% and 110%, and the private refusal at 110%. Record the results. Confirmed done by the developer on November 29, 2026.
- [x] 4.5 Get a reviewer pass on the diff and resolve blocking findings. Confirmed done by the developer on November 29, 2026.
