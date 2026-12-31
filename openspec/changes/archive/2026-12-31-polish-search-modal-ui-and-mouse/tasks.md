# Tasks

## 1. Theme-Consistent Search Modal Rendering & Excerpt Highlighting

- [x] 1.1 Record `matchStart` and `matchLen` (rune offsets within `excerpt`) on `searchResult` in `internal/ui/search.go` (with case-insensitive fallback against the active query), and verify exact Unicode and ASCII span offsets in `internal/ui/search_test.go`.
- [x] 1.2 Refactor `renderSearch` in `internal/ui/search.go` to use `painter` (`th.selBg` + accent `▌` cursor bar), styled item/artifact/source labels, inline matched-substring highlighting (with smart leading-context trimming so matches stay visible in narrow rows and underline fallback for ASCII/no-color profiles), italic empty/loading states, `i of N` box counter, and responsive `fitModalHints` footer; update and expand rendering unit tests in `internal/ui/search_test.go` (including dark/light/OLED themes and `60 × 16` layout).

## 2. Mouse Parity, Paging, Overlay Exclusivity & Docs

- [x] 2.1 Add shared `searchLayout(r)` geometry, tracked `search.offset` with `clampSearchCursor()`, `closeSearch()`, `pgup`/`pgdown` paging in `handleSearchKey`, overlay exclusivity in `openSearch()`, resize clamping in `internal/ui/model.go`, and mouse wheel, row-click-to-open, and outside-click-to-dismiss routing in `internal/ui/model_mouse.go`; verify with unit tests in `internal/ui/search_test.go`.
- [x] 2.2 Update Search modal descriptions in `README.md` and `docs/fork-changes.md` and verify documentation matches implemented controls.

## 3. Verification

- [x] 3.1 Run `gofmt`, `go vet ./...`, and `go test -race ./...` and confirm all packages compile cleanly and pass with zero race warnings.
- [x] 3.2 Run an end-to-end terminal UI integration check using writable loopback `ttyd` and Playwright MCP at `1280 × 720` (`TERM=xterm-256color`, `COLORTERM=truecolor`, `NO_COLOR` unset) against a PII-free fixture path (no OS username or personal path): verify `Ctrl+F` Search modal styling (`painter` selection, inline matched-span highlights on selected and unselected rows, styled footer hints), mouse wheel scrolling, clicking a result row to open & highlight it in Main, and clicking outside the modal to dismiss; capture `1280 × 720` PII-free verification screenshots for review and PR attachment, then stop `ttyd` and clean up temp fixtures.
