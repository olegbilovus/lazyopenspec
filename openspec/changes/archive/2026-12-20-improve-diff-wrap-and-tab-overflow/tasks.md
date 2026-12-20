# Tasks

## 1. Word-Boundary Diff Wrapping & Unwrapped Selection Metadata

- [x] 1.1 Update `wrapSpansWithMethod` and `renderGitLabDiffWithMethod` in `internal/ui/diffrender.go` to tokenize across styled spans, wrap flush-left at whitespace boundaries (moving oversized tokens to a new row before grapheme fallback), and populate `rowMeta{start, end, cont, wrapSep}`; verify with unit tests in `internal/ui/diffrender_test.go` covering prose word wrapping, cross-span changed tokens, leading indentation, oversized tokens, and exact terminal-width bounds across `WcWidth` and `GraphemeWidth`
- [x] 1.2 Update `extractSelectionWithMethod` and `applySelectionWithMethod` in `internal/ui/selection.go` to respect `rowMeta.end` and `rowMeta.wrapSep` while preserving blank diff source lines and gutter-only drag rejection; verify with unit tests in `internal/ui/diffselection_test.go` and `internal/ui/keyboard_selection_test.go` covering full and partial mouse/keyboard selections across word-wrapped rows, grapheme-wrapped tokens, padding-only drags, and blank diff lines

## 2. Direct Hidden-Tab Jumps on Overflow Arrows

- [x] 2.1 Update `tabBarLayout` and `clickMainHeader` in `internal/ui/mainpane_header.go` so `‹` targets `tabs[lo-1].key` and `›` targets `tabs[hi].key` directly (removing `headerHit.delta`), while keeping tab-bar wheel scrolling cycling one tab at a time; verify with unit tests in `internal/ui/tabs_test.go` asserting `›` jumps straight to the first hidden right tab, `‹` jumps straight to the first hidden left tab, and wheel scrolling still steps single tabs

## 3. Verification & Integration Checks

- [x] 3.1 Run `git diff --check`, `go vet ./...`, `go run honnef.co/go/tools/cmd/staticcheck@v0.8.2 ./...`, and `go test -race ./...` (recording any known host-environment note if applicable) and confirm all checks and `internal/ui` tests pass cleanly
- [x] 3.2 Run a live `ttyd` + Playwright MCP verification against a synthetic OpenSpec fixture: (a) open a Git/Activity diff with a long multi-word prose line and an oversized whitespace-free token and confirm words wrap cleanly at word boundaries without mid-word breaks while drag-copying yields the exact unwrapped single line without padding spaces; (b) open a 5-tab change in a narrow pane where `›` is visible while tab 0 is active, click `›` once, and confirm it jumps directly to the first hidden tab and shifts the tab window, then click `‹` to jump back to the first hidden left tab
