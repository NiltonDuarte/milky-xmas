## 1. Decisions

- [ ] 1.1 Developer confirms the chosen items in design.md (public offer message, 24 hours, 3 open offers, 50 Snowballs cap, which items cannot be traded)

## 2. Rules and storage

- [ ] 2.1 Core: `CheckSnowmanTrade` and `CheckSnowmanPurchase` with typed errors; table-driven tests for every spec scenario (swap, sale, purchase, plain and list items, already owned, not enough Snowballs, Yellow Snowballs, empty offer)
- [ ] 2.2 Tuning: `snowman.shop_price`, `snowman.offer_ttl`, `snowman.max_offers` with defaults, validation and tests, and `tuning.yaml`
- [ ] 2.3 Store: `snowman_offers` table and transaction for accept, purchase, cancel and expiry, including clearing a worn part and the history rows; SQLite and fixture tests that a failure leaves nothing moved and that a second accept moves nothing

## 3. Use cases

- [ ] 3.1 App: make, answer, cancel and list offers, and buy an item, through the same shell for both adapters; tests with a failing store for the effect order

## 4. Interfaces

- [ ] 4.1 Discord: `/snowman trade` builder, the offer message and its buttons, `/snowman shop`; each handler acknowledges first; tests with a fake transport (`TestGrinchActionAcknowledgesBeforeWorkingAndReportsFailuresPrivately` style)
- [ ] 4.2 Local chat: the commands in design.md with tests
- [ ] 4.3 Guides, help, README, CHANGELOG, mod guide, `/snowman` command text

## 5. Acceptance

- [ ] 5.1 Test server with `unlock_all` off: swap, sale, purchase, decline, cancel, expiry, wearing the traded item, and a restart with an open offer
- [ ] 5.2 `go fmt ./...`, `go vet ./...`, `go test -race -count=1 ./...`, `openspec validate add-snowman-trading --strict`
- [ ] 5.3 Developer approval before deploying to production, between Grinch fights
