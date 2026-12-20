# Tasks

## 1. Aligned List Conflict Markers and Help Legend

- [x] 1.1 Relocate the list-row conflict indicator in `internal/ui/conflicts.go` and `internal/ui/render_list.go` to a compact red `!N` segment placed left of `PDST` / requirement counts alongside validation markers, share the right-side layout offset helper with `clickListConflict`, and verify via unit tests in `internal/ui/conflicts_test.go` that `PDST`/progress columns stay aligned and clicking `!N` opens the Problems tab at both wide (`120×40`) and narrow (`60×20`) widths.
- [x] 1.2 Update the `?` Help legend in `internal/ui/render_help.go` to distinguish row `!N` conflict markers from header `N conflicts` indicators and yellow `!` validation warnings, and verify the updated legend copy in `internal/ui/responsive_test.go` (or `internal/ui/conflicts_test.go`).

## 2. Unified Problems Tab, Capability Conflict Tabs, and Compact Deduplication

- [x] 2.1 Update `problemsTab` in `internal/ui/problems.go` to format the tab uniformly as `✗ Problems N` (when any validation error or conflict is present) or `! Problems N` (warnings only), and verify all four combinations (errors only, warnings only, conflicts only, errors + conflicts) with unit tests in `internal/ui/problems_test.go` and `internal/ui/conflicts_test.go`.
- [x] 2.2 Update `openConflictTab` in `internal/ui/conflicts.go` to include `source.Capability` in ad-hoc tab labels (`Δ <capability> [<source>]`, `<capability>/spec.md [<source>]`, and `Deleted <capability> [<source>]`), and verify all three label formats in `internal/ui/conflicts_test.go`.
- [x] 2.3 Propagate `compact` layout state into `renderProblems` and `syncMain`'s `contentKey` (`internal/ui/mainpane.go`, `internal/ui/problems.go`) so compact `60×16` Problems views with conflicts only omit the redundant top `N conflicts` summary line, and verify row selection and resize re-rendering in `internal/ui/responsive_test.go`.

## 3. Session Switcher Local Counts and Freshness Dot Contrast

- [x] 3.1 Update `renderSessionRow` in `internal/ui/session_rows.go` to display `N local` for sessions belonging to a multi-worktree group and `N active` for single-checkout sessions, and verify both labels in `internal/ui/session_test.go` / `internal/ui/worktrees_test.go`.
- [x] 3.2 Increase dark-theme luminance separation between `fresh` (`<15s`) and `warm` (`<2m`) colors in `internal/ui/theme.go` (`default`, `gruvbox`, `dracula`, `matte-industrial`), and add a unit test in `internal/ui/theme_test.go` verifying distinct `fresh` vs `warm` contrast across all built-in dark palettes.

## 4. Verification and Integration Check

- [x] 4.1 Run `gofmt -l .`, `go vet ./...`, `go run honnef.co/go/tools/cmd/staticcheck@v0.8.2 ./...`, and `go test -race ./...` and confirm all checks pass cleanly.
- [x] 4.2 Run a live `ttyd` + Playwright MCP integration check at `1280×720` and `60×16` against a temporary multi-worktree repo + non-Git second repo with conflicts and validation errors, verifying: aligned `PDST`/progress columns with clickable `!N` markers on Changes/Specs rows, updated `?` Help legend, `✗ Problems N` tab label, capability-qualified conflict jump and deletion tabs (`Δ user-auth [...]`, `Deleted deleted-spec [...]`), non-duplicated compact `60×16` conflict Problems body, `N local` vs `N active` in the `x` Session Switcher, and visibly distinct `<15s` vs `<2m` freshness dots; then stop `ttyd` and remove the temporary fixtures.
