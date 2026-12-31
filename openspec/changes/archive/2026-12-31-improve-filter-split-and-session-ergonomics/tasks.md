# Tasks

## 1. Frictionless Filter Clearing (`Esc` & Clickable Title Badge)

- [x] 1.1 Wire `Esc` on a focused list panel (`Changes`, `Specs`, `Archive`, `Activity`) in `internal/ui/model_key.go` to clear its active `/` filter (restoring pre-filter selection) when no error/selection/modal is active, and advertise `esc clear` in `internal/ui/render_status.go`; verify with unit tests in `internal/ui/`.
- [x] 1.2 Render an interactive `/query (N) ×` filter badge in list panel titles and compact portrait filter headers (`internal/ui/render_list.go`, `internal/ui/filter.go`) and wire left-clicking `×` to clear and left-clicking `/query (N)` to focus and edit in `internal/ui/model_mouse.go`; verify with unit tests covering both normal and compact portrait layouts.

## 2. Resizable Landscape Sidebar Split (`<`, `>`, `=`, & Border Drag)

- [x] 2.1 Add `sidebarPct` (`0` = default, `25`–`55%`) and `resizingSplit` to `internal/ui/model.go` & `internal/ui/layout.go`, wire `<`, `>`, and `=` in `internal/ui/model_key.go` (no-op in portrait or zoom; brief footer notice), and wire left-click + drag + release on the landscape vertical split border in `internal/ui/model_mouse.go`; verify with unit tests covering clamping, reset, portrait/zoom no-ops, and border drag without triggering text selection.

## 3. Session Switcher `Tab` Directory Autocomplete & Docs

- [x] 3.1 Implement cross-platform filesystem `Tab` / `Shift+Tab` directory completion (`completeDirectoryCandidates`) in `internal/ui/session.go` for `x` → `a` (`Add directory:`), preserving leading `~`, skipping hidden dot-dirs unless `.` is typed, appending a trailing separator on unique matches, cycling multiple matches, resetting on edits, and showing `tab complete` in the prompt hints; verify with unit tests covering unique match, multi-match cycling, `~` preservation, dot-dirs, and symlinks.
- [x] 3.2 Update `?` Help (`internal/ui/render_help.go`), `README.md`, and `docs/fork-changes.md` to document `Esc`/clickable filter clearing, `<`/`>`/`=` and border-drag sidebar resizing, and `Tab` session directory completion, and verify with Help unit tests.

## 4. Verification

- [x] 4.1 Run `gofmt`, `go vet ./...`, and `go test -race ./...` and confirm all packages compile cleanly and pass with zero race warnings.
- [x] 4.2 Run an end-to-end terminal UI integration check using writable loopback `ttyd` and Playwright MCP at `1280 × 720` (`TERM=xterm-256color`, `COLORTERM=truecolor`, `NO_COLOR` unset) against a PII-free mapped fixture (`W:\...`, zero OS username or personal paths): verify `/` filter commit → `/query (N) ×` title badge + `esc clear` hint → `Esc` clearing & click-to-clear, `<`/`>`/`=` sidebar resize + border drag, and `x` → `a` `Tab` directory completion cycling; capture `1280 × 720` PII-free verification screenshots for review and PR attachment, then stop `ttyd` and clean up temp fixtures.
