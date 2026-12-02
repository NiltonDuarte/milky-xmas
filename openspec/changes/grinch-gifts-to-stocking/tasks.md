# Tasks

## 1. Gifts

- [x] 1.1 Pay 🎁 picks as gifts in the stocking, mark new fights, and change the texts. Test the reply, the stocking, and stale clicks.
- [x] 1.2 Pick the rarity by the points (1–2 Normal, 3–4 Rare, 5 Epic). Test each tier.
- [x] 1.3 Pay the old fights once per server at start. Test the estimate, the marked fights, another server, and a second start.

## 2. Verification

- [x] 2.1 Run `go fmt ./...`, `go vet ./...`, `go test -race -count=1 ./...`, and `openspec validate grinch-gifts-to-stocking --strict`.
- [ ] 2.2 Discord: pick 🎁 in a fight and check the stocking; check the log line of the payment on the first start in production.
