# Tasks

## 1. Diff renderer row metadata

- [x] 1.1 Add a `rowMeta` type (kind chrome/code, code `start` column, `cont` flag) in `internal/ui` and make `renderGitLabDiff` return it alongside the rendered string, one entry per output row; verify with a `diffrender` unit test asserting header/rule/hunk rows are chrome, code rows have `start = gutterW + 2`, and wrapped continuation rows have `cont = true`
- [x] 1.2 Cover the narrow-pane layout (width < 26, no gutter) in the same test and verify `start` is 2 there

## 2. Selection honors row metadata

- [x] 2.1 Teach `applySelection` to skip chrome rows and clamp each code row's highlighted range to `start`; verify with `selection_test.go` cases showing the gutter and sign column are never styled and a gutter-anchored drag highlights from the first code character
- [x] 2.2 Teach `extractSelection` the same clamping, chrome skipping, and `cont` joining (no `\n` at wrap points, trailing-space trim only on the final piece of a joined line); verify with tests for add/del/context rows, a drag across a hunk bar and header, a three-row wrapped line, and a selection ending mid-wrap
- [x] 2.3 Confirm `nil` metadata reproduces today's output exactly; verify the existing markdown and plain-fallback selection tests pass unchanged

## 3. Wire metadata through the model

- [x] 3.1 Store `docRows` beside `docLines` in `syncMain`, `syncMainActivity`, and `session.go`, setting it only for `renderGitLabDiff` output and `nil` otherwise (messages, markdown, `colorDiff` fallback); verify with a model test that a git diff and an Activity diff both copy code-only text via the release-to-copy and `y` paths
- [x] 3.2 Pass `docRows` into `applySelection` / `extractSelection` from `refreshViewportSelection` and `copySelection`; verify the footer copy notice counts the cleaned text (e.g., `Copied 2 lines` for two code rows, not the raw rows)

## 4. Clear selections with nothing to copy

- [x] 4.1 In `handleRelease`, clear the selection and return no command when the text the selection would copy is empty (add a `selectedText()` helper shared with `copySelection`); verify with model tests that a drag inside one diff row's gutter, inside the header bar, and across only header/rule/hunk rows each leave `sel` cleared, copy nothing, show no copy notice or `esc clear` footer hint, and let the first `esc` return focus to the list
- [x] 4.2 Cover the non-diff case and the control case; verify a drag over blank markdown cells also clears, a drag that includes code still keeps its selection and copies once, and the new tests fail when the old `!hasRange()` check is restored

## 5. Integration

- [x] 5.1 Run `gofmt`, `go vet ./...`, and `go test -race ./...` and verify all pass
- [x] 5.2 Manually drag-select across added, removed, and wrapped lines in a `d` diff and an Activity diff, paste the clipboard, and verify only code text with no gutter, `│`, or `+`/`-` markers appears
