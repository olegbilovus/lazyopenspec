# Tasks

## 1. Layout Mode Cycle & Transient Footer Feedback

- [x] 1.1 Update the `v` key handler in `internal/ui/model_key.go`, transient notice helper/expiry in `internal/ui/model.go` and `internal/ui/render_status.go`, and `?` Help entry in `internal/ui/render_help.go` so `v` cycles through pinned portrait, pinned landscape, and `auto` (always flipping on the first press from `auto`) and displays a transient footer notice (`Layout: portrait`, `Layout: landscape`, or `Layout: auto`); verify with unit tests in `internal/ui/model_test.go` covering wide and narrow 3-press cycles, returning to automatic breakpoint behavior on resize, notice expiry, and `?` Help wording

## 2. Proportional Focus-Stable Sidebar Height Allocation

- [x] 2.1 Update `allocate` and `sideHeights` in `internal/ui/layout.go` to distribute surplus sidebar rows (`left > 0`) proportionally by `share` using deterministic largest-remainder integer apportionment rather than dumping them onto the focused panel (removing the unused `focus` parameter from `allocate`); verify with unit tests in `internal/ui/model_test.go` confirming `sum(rows) == total`, balanced panel heights for empty/1-item repos, unchanged panel heights when focus moves across `1`–`4` and `0`, and unchanged squashed-mode behavior below `minNormal`

## 3. Whole-Hint Priority Fitting on Narrow Modals

- [x] 3.1 Add a shared `fitModalHints` helper and apply it in `renderSessionsOverlay` (`internal/ui/session.go`) and `renderThemesOverlay` (`internal/ui/theme_picker.go`) so wide terminals preserve all full hints while narrow terminals (such as `60×16`) fit whole priority hints without mid-token ellipsis truncation; verify with unit tests in `internal/ui/session_test.go` and `internal/ui/theme_test.go` covering `60×16` (1 and 2+ sessions) and wide `140×40` renders

## 4. Verification & Integration Checks

- [x] 4.1 Run `git diff --check`, `go vet ./...`, `go run honnef.co/go/tools/cmd/staticcheck@v0.8.2 ./...`, and `go test -race ./...` (recording any known host-environment note if applicable) and confirm all checks and `internal/ui` tests pass cleanly
- [x] 4.2 Run a live `ttyd` + Playwright MCP verification against a synthetic empty/1-change OpenSpec fixture: (a) at `1280×720`, verify sidebar panels are balanced (no 30-row empty Changes cavern) and stay vertically stable when switching focus (`1` -> `2` -> `0`), then press `v` three times confirming `Layout: portrait` -> `Layout: landscape` -> `Layout: auto` in the footer; (b) at compact `60×16`, open `x` Session Switcher and `t` Theme Picker and confirm whole footer hints (`enter switch`, `a add dir`, `d close`, `esc/x close` and `enter apply`, `1-7 pick`, `j/k preview`, `esc/t cancel`) render with zero mid-token `…` truncation
