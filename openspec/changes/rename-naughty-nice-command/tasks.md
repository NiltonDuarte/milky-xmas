# Tasks

## 1. Changes

- [x] 1.1 Rename the command in registration, handlers, local chat, guides, and docs. Test registration, handling, and the listed commands.
- [x] 1.2 Choose the Gift Rain picture at random and change the drop headline. Test each picture and the message.

## 2. Verification

- [x] 2.1 Run `go fmt ./...`, `go vet ./...`, `go test -race -count=1 ./...`, and `openspec validate rename-naughty-nice-command --strict`.
- [ ] 2.2 Discord test server: run `/naughty or-nice-list`, check `/aura` is gone, and trigger both kinds of drop.
