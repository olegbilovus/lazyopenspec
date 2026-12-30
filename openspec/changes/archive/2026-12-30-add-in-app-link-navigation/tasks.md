# Tasks

## 1. Link Resolution, In-App OpenSpec Routing & Navigation History

- [x] 1.1 Refactor link classification in `internal/ui/markdown_links.go` to return structured web, same-document `#fragment` anchor, and local file targets (supporting `#fragment` on local paths and Windows volume paths) and verify with unit tests in `internal/ui/markdown_links_test.go`.
- [x] 1.2 Implement tracked OpenSpec target lookup (`resolveOpenSpecTarget`) across main specs, active change artifacts, archived change artifacts, `config.yaml`, and linked Git worktrees using canonical path normalization, revealing filter-hidden rows when needed, and falling back to `$VISUAL`/`$EDITOR`/`vi` only for non-OpenSpec local files; verify with unit tests covering single-repo, filter-hidden, and linked-worktree targets.
- [x] 1.3 Add per-session Back/Forward navigation history (`navBack`/`navForward`, capped at 64 entries) to `internal/ui/session.go` and wire `backspace`, `ctrl+o`, `alt+left` (Back) and `alt+right` (Forward) in `internal/ui/model_key.go`, restoring panel, item, tab, Activity version, diff state, and exact scroll offset while skipping deleted targets; verify with unit tests in `internal/ui/markdown_links_test.go`.

## 2. Markdown `#fragment` Heading Anchor Navigation

- [x] 2.1 Implement on-demand Goldmark heading ID extraction (`parser.WithAutoHeadingID()`, including duplicate `-1`/`-2` suffixes) and source-line-to-rendered-row lookup reusing `mdRenderer.outlineRows` plus `m.tocRows` offset in `internal/ui/markdown_links.go` and `internal/ui/mainpane.go`, reporting clean errors when a fragment heading is missing without losing viewer usability.
- [x] 2.2 Wire same-document `#heading` and cross-file `path.md#heading` scrolling (via `pendingAnchor` consumed in `installMainContent`) and verify with unit tests covering standard headings, `Requirement:`/`Scenario:` slugs, duplicate headings, TOC-expanded vs collapsed offsets, cross-file fragments, and missing-anchor errors.

## 3. Keyboard Link Picker Overlay (`L`) & Discoverability

- [x] 3.1 Extract logical rendered links (`docLink{label, target, line}`) alongside `docLinks` spans in `internal/ui/markdown_links.go` (preserving wrapped link labels and shifting `line` by `m.tocRows` in `internal/ui/outline.go`), and verify with unit tests covering wrapped links, formatted labels, autolinks, and duplicate destinations.
- [x] 3.2 Implement the centered Link Picker overlay (`L`) in a new `internal/ui/link_picker.go` (integrated with `model.go`, `model_key.go`, `model_mouse.go`, and `render.go`) showing label, destination, and kind badge (`spec`, `change`, `archive`, `config`, `anchor`, `editor`, `web`, `missing`), pre-selecting the first link at or below viewport top, supporting `j`/`k`/arrows/`g`/`G`/wheel, `enter`/`l`/`right`/`1`–`9`/click, and `esc`/`L`/outside click, with responsive `fitModalHints`; verify with unit tests including 60×16 compact rendering.
- [x] 3.3 Add `L links` and `backspace back` contextual hints in `internal/ui/render_status.go`, update `?` Help in `internal/ui/render_help.go`, and document the new link navigation and picker controls in `README.md` and `docs/fork-changes.md`; verify with Help and footer unit tests.

## 4. Verification

- [x] 4.1 Run `gofmt`, `go vet ./...`, and `go test -race ./...` and confirm all packages compile cleanly and pass without race warnings.
- [x] 4.2 Run an end-to-end terminal UI integration check using writable loopback `ttyd` and Playwright MCP at `1280 × 720` (`TERM=xterm-256color`, `COLORTERM=truecolor`, `NO_COLOR` unset) against temporary OpenSpec fixtures containing cross-spec links, `#fragment` anchors (same-doc and cross-file), and external links: verify opening the `L` Link Picker, activating a cross-spec link in-app, scrolling to a `#fragment` heading, returning with `backspace`/`ctrl+o`, and clean teardown of `ttyd` and temp directories.
