# Tasks

## 1. Pure-Go Diff Engine and GitLab MR Diff Renderer

- [x] 1.1 Create `internal/diffx` with `Unified`, `Parse`, and `WordDiff` (handling common prefix/suffix trimming, safe fallback for very large files, unified hunk line numbers, `+`/`-` stats, and token-level inline word spans), and verify with unit tests in `internal/diffx/diff_test.go` covering additions, deletions, modifications, empty files, identical files, and parsing real `git diff` output
- [x] 1.2 Add light/dark GitLab MR diff palette styles (`diffAddBg`, `diffAddWord`, `diffDelBg`, `diffDelWord`, `diffHunkBg`, `diffHeaderBg`) in `internal/ui/theme.go` and implement `renderGitLabDiff` in `internal/ui/diffrender.go` (file header bar with `+N -M` and source badge, dual old/new line-number gutter, full-width tinted row backgrounds, inline word highlights, and width-safe line wrapping), wiring `colorDiff` in `internal/ui/mainpane.go` to use it; verify with unit tests checking line numbers, word highlights, and exact width bounds

## 2. Grouped Activity Version History and Expandable Menu

- [x] 2.1 Implement in-memory `activityEntry` / `fileVersion` tracking in `internal/ui/activity.go` and integrate it into `applySnapshot` in `internal/ui/model.go` (capturing pre-edit baseline `v1` on first edit of an existing file, appending `v2..vN` on subsequent content changes up to 50 versions/file, re-linking entries on `EventArchived`, grouping file edits newest-first alongside non-file lifecycle events, and clearing versions on `c`), and verify with unit tests in `internal/ui/activity_test.go`
- [x] 2.2 Implement flattened `activityRow` projection with single-expanded accordion (`expandedActivityKey`), cursor anchor persistence by `(entryKey, versionNum)` across reloads, and Activity menu rendering (`vN..v1` indented child rows with timestamps and version count badges on parent rows) in `internal/ui/render.go` and `internal/ui/model.go`, and verify with unit tests covering click/keyboard expansion, scrolling, and cursor stability

## 3. Activity Historical Viewing and Context-Aware Diff Mode (`d`)

- [x] 3.1 Track Activity viewing context (`fromActivity`, selected entry/version) in `internal/ui/model.go` and update `syncMain()` / `tabBar()` in `internal/ui/mainpane.go` so viewing an Activity entry/version renders that captured markdown snapshot with a `[vK of N]` badge, pressing `d` in Activity diffs `v(K-1) → vK` (or `openspec/specs/<cap>/spec.md → v1` for `v1` of a delta spec targeting an existing spec, or `"" → v1` for a new non-spec file) via `renderGitLabDiff`, and switching to Specs/Changes/Archive (or jumping with `enter`) restores live-file and `git diff HEAD` mode; verify with unit tests and update `README.md` and `?` help text if needed
- [x] 3.2 Implement `spec.ApplyDelta(mainSpec, deltaSpec)` in `internal/spec/apply.go` to project `RENAMED`, `REMOVED`, `MODIFIED`, and `ADDED` delta sections onto an existing main spec in memory without deleting untouched requirements, wire it into Activity `v1` delta-spec diffs in `internal/ui/mainpane.go`, and verify with unit tests in `internal/spec/apply_test.go` and `internal/ui/activity_test.go`
- [x] 3.3 Seed Activity on initial load (`prev == nil`) with all artifacts of active (unarchived) changes as `v1` ordered newest-first by `ModTime` (without triggering `lastSeen` or follow jumps), and verify with unit tests in `internal/ui/activity_test.go` that active change files are immediately readable/diffable at startup while archived changes are excluded

## 4. Verification

- [x] 4.1 Run `gofmt`, `go vet ./...`, `go build ./...`, `go test -race ./internal/diffx ./internal/ui ./internal/gitx .` (or `make check`), and `openspec validate add-activity-version-diffs --strict` and verify all checks and tests pass
