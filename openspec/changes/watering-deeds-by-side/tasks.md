# Tasks

## 1. Behavior

- [x] 1.1 Add `WaterNeutral` (default 3) and `WaterDeed` to `core.AuraRules`, and validate 0 to 49. Test both edges of each side, 0, and `water_neutral: 0`.
- [x] 1.2 Move the aura toward the player's side in `app.Tree`, with the aura used for the water power, the scale, and the daily limit. Make `Watering.GoodDeeds` a signed `Deeds`. Test every scenario of "Watering follows the player's side", including a failed aura save.
- [x] 1.3 Count `BadWaters` and `NeutralWaters` in `core.Tree` and use them in Good eggs and Bad eggs. Test one watering on each side and a tree saved before this change.
- [x] 1.4 Read `aura.water_neutral` in the tuning file adapter. Test the default, the range, and that the bundled `tuning.yaml` loads.

## 2. Texts

- [x] 2.1 Show `😈 Bad deeds +1` in the watering reply.
- [x] 2.2 Update the `/guide` aura and tree topics and `/mod-guide` from the tuning. Test the default and `water_neutral: 0`.
- [x] 2.3 Update the README, `tuning.yaml`, `CHANGELOG.md`, and the updates topic (`gifttext/updates.go`).

## 3. Verification

- [x] 3.1 Run `go fmt ./...`, `go vet ./...`, `go test -race -count=1 ./...`, and `openspec validate watering-deeds-by-side --strict`.
- [ ] 3.2 Local chat: water at +10, 0, and −10 (set with gifts and Coal), and check the reply, `/naughty or-nice-list`, and `/stats bad` and `/stats good`.
- [ ] 3.3 Discord test server: the public watering box with each deed line, and the guide topics.
- [ ] 3.4 Get a reviewer pass on the diff and resolve blocking findings.
- [ ] 3.5 Developer approval before deploying to production, between Grinch fights.
