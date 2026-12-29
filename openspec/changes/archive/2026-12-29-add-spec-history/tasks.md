# Tasks

## 1. Archive-to-capability history index

- [x] 1.1 Extend `snapshotViewIndex` in `internal/ui/view_index.go` to index archived delta specs by target capability ID in Archive order (newest-first), computing per-capability `spec.DeltaStats` via `spec.ParseDelta` and preserving change ID, display name, archive date, relative delta path, and proposal summary. Add unit tests in `internal/ui/view_index_test.go` verifying multi-capability archived changes, newest-first ordering, specs without archived deltas, and multi-worktree native capability ID resolution (`go test ./internal/ui -run TestViewIndex`).

## 2. History tab, header chip, and Archive jump navigation

- [x] 2.1 Add synthetic `!history` tab support (`History N`) in `internal/ui/mainpane.go` and `internal/ui/history.go`, placed after `spec.md` and pending `Δ` tabs and before any conflict source or `Problems` tab on main specs with archived deltas (never on `config.yaml`, Changes, or Archive). Add unit tests in `internal/ui/history_test.go` verifying tab placement, omission when empty or on `config.yaml`, and live updates when a change is archived (`go test ./internal/ui -run TestHistory`).
- [x] 2.2 Add the clickable `History N` chip to `specHeaderRow3` in `internal/ui/mainpane_header.go` and bind `H` in `internal/ui/model_key.go` from `Specs` or `Main` (non-Activity) to toggle `History` (focusing `Main` and opening `History`, or returning to `spec.md` while preserving focus when already on `History`), leaving focus and tab unchanged when unavailable. Add unit tests in `internal/ui/history_test.go` covering `H` toggle, chip clicks, and no-op contexts (`go test ./internal/ui -run TestHistory`).
- [x] 2.3 Implement `History` viewport rendering, keyboard navigation (`j`/`k`/arrows/`g`/`G`/`home`/`end`), mouse click hit-testing across wrapped rows, and `openHistoryEntry` jumping to `[3] Archive` on `Δ <capability>` in Markdown mode (including revealing filtered Archive entries via `filterReveal`, preserving selection across live reloads, and enforcing non-TOC / non-selectable / non-diff / non-editor / non-search boundaries). Add unit tests in `internal/ui/history_test.go` covering narrow wrapping, click targets, filtered Archive jumps, 60×16 compact portrait navigation, non-Git repos, and view boundaries (`go test ./internal/ui -run TestHistory`).

## 3. Discoverability and documentation

- [x] 3.1 Update contextual footer hints in `internal/ui/render_status.go` (`H history` when available on a main spec; `enter open archive`, `j/k select`, `[ ] tab`, and `H spec` when `History` is active), `?` Help in `internal/ui/render_help.go`, `README.md`, and `docs/fork-changes.md`. Add unit tests verifying footer hints and Help entries across standard and narrow widths (`go test ./internal/ui -run 'TestHistory|TestHelp|TestResponsive'`).

## 4. Integration and full verification

- [x] 4.1 With writable loopback `ttyd` and Playwright MCP when available at a 1280×720 viewport, launch `lazyopenspec` against a temporary fixture containing a main spec with multiple archived deltas (and without Git required): select the spec in `[2] Specs`, verify the `History N` header chip and `History N` tab appear, press `H` to open `History`, confirm archived changes appear newest-first with dates and per-capability delta stats, press `j` and `Enter` to verify `[3] Archive` selects that archived change and opens its `Δ <capability>` tab in the main pane, then archive another active change on disk and verify `History` count updates live. Stop `ttyd` and clean up temporary fixtures, or report if `ttyd` or Playwright MCP is unavailable.
- [x] 4.2 Run `gofmt -l .`, `go vet ./...`, and `go test -race ./...` and resolve any issues.
