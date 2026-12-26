## 1. Implementation

- [x] 1.1 Core: `RandomEventsOpen`, the end on the Grinch, drop and quote rules, and the checks in `CanSpawn` and `QuoteRules.Observe`. Test each scenario in the core.
- [x] 1.2 App: `ActivityDrops.Observe` stops at the end and does not count the message. Test it through the shell, with open drops still collectable.
- [x] 1.3 Tuning file: the `random_events.end` key (default never), the shipped file sets 2026-12-26T05:00:00Z. Test parsing, the default and the shipped file.
- [x] 1.4 Guide updates topic, README, CHANGELOG.

## 2. Verification

- [x] 2.1 `go fmt ./...`, `go vet ./...`, `go test -race -count=1 ./...`, `openspec validate end-random-events --strict`.
- [ ] 2.2 After the deploy: no Grinch, drop or quote appears in the event channels, and snowballs, gifts, Coal and opening gifts still work.
