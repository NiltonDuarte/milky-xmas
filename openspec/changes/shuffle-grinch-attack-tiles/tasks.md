# Tasks

## 1. Shuffle

- [x] 1.1 Draw the attack tiles again after each accepted hit. Test the shuffle and the refused click.

## 2. Verification

- [x] 2.1 Run `go fmt ./...`, `go vet ./...`, `go test -race -count=1 ./...`, and `openspec validate shuffle-grinch-attack-tiles --strict`.
- [ ] 2.2 Discord test server: click the same button repeatedly in the attack phase and check that the tiles change.
