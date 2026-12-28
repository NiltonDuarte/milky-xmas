# Tasks

## 1. Core and storage

- [x] 1.1 Add `core.Flame` and `FlameRules` with `At` (fixed loss per interval, `Since` rules like the tree) and `Feed` (pieces that fit, `ErrFlameFull`, event over). Test each scenario of "The server has one flame" and "Players feed the flame with Coal".
- [x] 1.2 Add the `demon` tuning section in the core (defaults, validation) and in the tuning file adapter, and add it to `tuning.yaml` with comments. Test the defaults, both ends of each range, a value out of range, and that the bundled file equals the defaults.
- [x] 1.3 Store the flame and the Coal burned per player in SQLite, following the tree store (load, compare-and-save, migration). Test a save, a reload and a lost save race.

## 2. Use case

- [x] 2.1 Add the `Flame` use case in `app`: load the flame and the stocking, call the core, spend the Coal, save, and write the `burn_coal` history row. Test the order of effects, a failed save leaving the Coal, the aura unchanged, and the refusals.

## 3. Interfaces

- [x] 3.1 Add `/burn coal` and `/burn view` to the local chat. The buttons are Discord only. Test parsing and the replies.
- [x] 3.2 Add the Discord command and handler: defer privately first and keep every result private, with the Share button and the Dedicate menu on a success. Test the acknowledgement order, the private result, the refusals without buttons, Share once, Dedicate (and the refused dedications), and a failed post.
- [x] 3.3 Add the flame text in `gifttext` (bar, state line, top five). Test lit, low, out and the empty ranking.

## 4. Documentation

- [x] 4.1 Add the demon to the guide, moderator guide and help, the README, the CHANGELOG and the updates topic, with the numbers from the tuning.

## 5. Picture (art not drawn yet)

- [x] 5.0 Art guide: the layout of the canvas and the five states (`art-guide/`).
- [x] 5.0.1 Developer sends the fireplace reference (three frames of the Foodie Beauty video, 2026-12-22); the details are in "The fireplace" of the design, and the guide images follow them.
- [x] 5.0.1b Developer confirms the choices in "The picture" of the design (goat on the rug, monkey only in the last two states). Confirmed 2026-12-22. One picture per reply is a default for the implementation to check.
- [ ] 5.0.2 Developer draws the layers (room, decor, goat, horns, four fires, two burning goats, two monkeys, sparks).
- [x] 5.0.3 (done in 6.6) Add `flameart` (embed and stack the layers by state), a `FlameState` rule in `core` that the text and the picture share, and the picture in the Discord reply of `/burn view` and `/burn coal`, kept through Share and Dedicate. Test that each of the five levels picks its layers, that every layer file exists, and that the handler acknowledges before drawing.
- [x] 5.0.4 (done in 6.5) Describe the picture in the guide and the README.

## 6. Rework: `/fire festival` (replaces `/burn coal` and `/burn view`)

- [x] 6.1 Remove `demon.max_burn` (core rules, validation, tuning file, `tuning.yaml`, tests).
- [x] 6.2 Texts in `gifttext`: the festival panel, feeding, dedicating, refusals, and the hints that say "Use /fire festival".
- [x] 6.3 Discord: the `/fire festival` command, the panel with the Feed button, the player menu and the Dedicate button, and their handlers. Test the acknowledgement order, the private panel, feeding, choosing and refusing a player, dedicating (posted once, only two mentions), failures that reach the player, and old IDs.
- [x] 6.4 Local chat: `/fire festival`, `/fire festival feed`, `/fire festival dedicate <player>`.
- [x] 6.5 Guides, help, README, CHANGELOG say `/fire festival`.
- [x] 6.6 Placeholder picture for the five states, the `flameart` package and the picture in the panel and in the dedication post. The developer's drawings replace the placeholders.
- [x] 6.7 After a burning, a receipt right above the button shows the Coal spent and the Coal left, so every press visibly changes the panel. Refusals show in the same place.
- [x] 6.8 The receipt adds up the Coal thrown since the panel was opened, `/fire festival` ranks three players and the demon topic of `/guide` ranks everybody.
- [x] 6.9 Restart the festival with the flame out (`start_level: 0`, and once per server for a flame already fed), keeping the ranking.

## 7. Verification

- [x] 7.1 Run `go fmt ./...`, `go vet ./...`, `go test -race -count=1 ./...`, and `openspec validate add-demon-flame --strict`.
- [x] 7.2 Local chat: `/fire festival`, `/fire festival feed` and `dedicate` with Coal and without, and a full flame.
- [x] 7.3 Discord test server: registration of `/fire festival`, the panel with its picture, Feed the flame, choosing a player, the Dedicate post, private refusals, and the guide topics.
- [ ] 7.4 Get a reviewer pass on the diff and resolve blocking findings.
- [x] 7.5 Developer approval before deploying to production, between Grinch fights.

The developer tested `/fire festival` on the Discord test server and approved publishing it on 2026-12-28.
