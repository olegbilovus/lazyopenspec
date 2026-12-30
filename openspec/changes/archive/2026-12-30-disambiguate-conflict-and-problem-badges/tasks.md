# Tasks

## 1. Distinct conflict badges (`⇄N`) and clickable row diagnostic hitboxes

- [x] 1.1 Update `internal/ui/conflicts.go` (`listRowRight` and `clickListDiagnostic`), `internal/ui/model_mouse.go`, and `internal/ui/render_status.go` (`renderCompactStatus`) to render compact conflict badges as `⇄N` on Changes rows, Specs rows, and ultra-narrow compact status headers, and return exact click spans for both conflict (`⇄N`) and validation (`✗N`/`!N`) markers so clicking either focuses the main pane and opens `Problems` while non-badge clicks only select the row. Update and add unit tests in `internal/ui/conflicts_test.go`, `internal/ui/problems_test.go`, and `internal/ui/responsive_test.go` covering `⇄N` rendering, `⇄1 !1` combined conflict+warning rows, flush-right `PDST`/requirement alignment, ultra-narrow compact status headers, and wide/narrow clicks on `⇄N`, `✗N`, `!N`, and non-badge cells (`go test ./internal/ui -run 'TestConflict|TestProblem|TestResponsive'`).

## 2. Help legend and documentation

- [x] 2.1 Update the `?` Help `Conflicts:` and `Problems:` legend in `internal/ui/render_help.go`, `README.md`, and `docs/fork-changes.md` to document `⇄N` on rows and clickable row `✗N`/`!N` validation markers. Update Help assertions in `internal/ui/problems_test.go` (`go test ./internal/ui -run 'TestProblem|TestHelp'`).

## 3. Integration and full verification

- [x] 3.1 With writable loopback `ttyd` and Playwright MCP when available at a 1280×720 viewport, launch `lazyopenspec` against a temporary fixture containing a change/spec with both a conflict (`⇄1`) and a validation warning (`!1`) as well as a spec with validation errors (`✗N`): verify `⇄1 !1` renders distinctly with aligned `PDST`/requirement columns, left-click a row's `⇄1` badge and a row's `✗N`/`!N` badge to confirm both focus the main pane and open the `Problems` tab, and verify `?` Help displays `⇄N` in the Conflicts legend. Stop `ttyd` and clean up temporary fixtures, or report if `ttyd` or Playwright MCP is unavailable.
- [x] 3.2 Run `gofmt -l .`, `go vet ./...`, and `go test -race ./...` and resolve any issues.
