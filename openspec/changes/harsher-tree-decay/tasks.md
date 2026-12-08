# Tasks

## 1. Behavior

- [x] 1.1 Add `DecayPercent` to `TreeRules` (default 3) and apply the loss per interval in `Tree.At`: rounded down, at least 1, nothing at 0%, with `Since` and the dry-tree rule unchanged. Test each scenario of "Steady water loss" and "Reserve keeps the tree alive", plus 0 for the old rule.
- [x] 1.2 Read `tree.decay_percent` in the tuning file adapter and validate 0 to 100 in the core. Test the default, both ends, a value out of range, and that the bundled `tuning.yaml` loads.

## 2. Texts

- [x] 2.1 Describe the loss from the tuning in the `/water` reply, `/guide` tree topic, and `/mod-guide` world topic. Test the default and 0.
- [x] 2.2 Add `decay_percent` to `tuning.yaml` with a comment, and update the README tree section (the loss and the three-hour reserve).
- [x] 2.3 Add the Big Freeze entry to `CHANGELOG.md` and the updates topic (`gifttext/updates.go`) under the release date, with the text in the design.

## 3. Verification

- [x] 3.1 Run `go fmt ./...`, `go vet ./...`, `go test -race -count=1 ./...`, and `openspec validate harsher-tree-decay --strict`.
- [ ] 3.2 Local chat: `/water` and `/guide tree` with the default tuning, and a tree at 110% read a few hours later with a short `decay_interval`.
- [ ] 3.3 Discord test server: the `/water` box, the guide topics, and the updates topic.
- [ ] 3.4 Get a reviewer pass on the diff and resolve blocking findings.
- [x] 3.5 Developer approval before deploying to production, between Grinch fights.
