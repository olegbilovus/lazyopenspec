# Tasks

## 1. Multi-Path CLI Discovery and Per-Session State Architecture

- [x] 1.1 Add `SessionTarget` and `Options.Sessions` (keeping `Root`/`Display` backward-compatible) and update `main.go` to resolve and deduplicate all positional path arguments into initial sessions; verify with unit tests covering single path, multiple paths, mixed flag ordering, and duplicate root deduplication
- [x] 1.2 Extract per-repository state into `sessionState` in `internal/ui/session.go` (embedded on `Model` via `*sessionState` backed by `sessions []*sessionState`), tag async messages (`scannedMsg`, `loadedMsg`, `gitMsg`, `diffMsg`) with `sessionID`, move poll scheduling to `Init()` + `pollMsg` across all sessions, and track `unreadCount`, `lastActivityAt`, `lastActivityDetail`, and `lastViewedAt` on background edits (keeping Follow mode scoped to the active session); verify with unit tests in `internal/ui/session_test.go`

## 2. Session Switcher Overlay (`x`), Header Badge, and Add/Remove Flows

- [x] 2.1 Implement the `x` Session Switcher overlay in `internal/ui/session.go` and `internal/ui/render.go` showing active (`*`) and unread (`●`) indicators, repo name/path, active change count, unread count (`+N new`), and last activity summary/time, with keyboard (`j`/`k`/arrows, `enter`, `1`–`9`, `esc`/`x`), mouse click/wheel switching, `d` close session (keeping at least 1 open), and `a` inline directory input (`bubbles/v2/textinput` with `~` expansion, quote trimming, validation, and duplicate detection); verify with unit tests in `internal/ui/session_test.go`
- [x] 2.2 Add the clickable `[active/total]` / `[active/total · +N new]` session pill to `renderHeader()` when 2+ sessions are open (wiring row-0 click in `handleClick`), update window title on session switch, add `x` to `?` help overlay and `README.md` (fork notes, Run examples, and Keys table), and verify with unit tests including `TestViewFitsTerminal` across all terminal sizes

## 3. Verification

- [x] 3.1 Run `gofmt`, `go vet ./...`, `go build ./...`, `go test -race . ./internal/ui ./internal/diffx ./internal/gitx`, and `openspec validate add-multi-session-switcher --strict` and verify all checks and tests pass
