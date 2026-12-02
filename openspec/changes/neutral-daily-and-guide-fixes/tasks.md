# Tasks

## 1. Behavior

- [x] 1.1 Neutral daily claim (one gift or Coal, chance by distance from 0), Naughty daily Coal, and watering outside the Naughty list. Test each list, both draws, and the chance.
- [x] 1.2 Advent doors until the event's end, with the January year. Test the edges and an opened door after the end.

## 2. Texts

- [x] 2.1 Guide, mod guide, stats, and README wording.

## 3. Verification

- [x] 3.1 Run `go fmt ./...`, `go vet ./...`, `go test -race -count=1 ./...`, and `openspec validate neutral-daily-and-guide-fixes --strict`.
- [ ] 3.2 Discord test server: `/daily claim` at a neutral aura, the guide topics, and the Advent texts.
- [ ] 3.3 Developer approval before deploying to production.
