# Tasks

## 1. Centered Floating Session Switcher (`x`)

- [x] 1.1 Add `sessionModalRect()` in `internal/ui/session.go`, size `sessionListHeight()` from the modal bounds, update `handleSessionClick()` to use `sessionModalRect()` and close on outside click, and composite `x` over the live UI via `overlayAt()` in `internal/ui/render.go`; verify with updated unit tests in `internal/ui/session_test.go` covering row click, outside-click dismissal, underlying panel visibility, and all terminal sizes

## 2. Centered Scrollable Help Modal (`?`)

- [x] 2.1 Add `helpOffset`, `openHelpOverlay()`, `closeHelpOverlay()`, `helpModalRect()`, `helpLines()`, `clampHelpOffset()`, `handleHelpKey()`, `handleHelpWheel()`, `handleHelpClick()`, and `renderHelpOverlay()` in `internal/ui/render.go` and `internal/ui/model.go` (compositing `?` over the live UI via `overlayAt()` with scroll position indicator, keyboard/wheel scrolling, and `esc`/`?`/`q`/outside-click dismissal); verify with unit tests in `internal/ui/model_test.go` covering short-terminal scrolling (`80×24`, `40×10`), keyboard/wheel/outside-click dismissal, and `TestViewFitsTerminal` down to `1×1`
- [x] 2.2 Update `docs/fork-changes.md` to document the unified centered floating modals (`x`, `t`, `?`) and scrollable `?` Help modal

## 3. Verification

- [x] 3.1 Run `gofmt`, `go vet ./...`, `go build ./...`, `go test -race . ./internal/ui ./internal/diffx ./internal/gitx`, `go tool govulncheck ./...`, and `openspec validate centered-floating-overlays --strict` and verify all checks and tests pass
