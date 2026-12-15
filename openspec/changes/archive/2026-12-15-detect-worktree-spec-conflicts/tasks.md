# Tasks

## 1. Worktree discovery and combined snapshots

- [x] 1.1 Add lock-free linked-worktree discovery and resolve the corresponding OpenSpec roots. Use parser and Git fixture tests for paths with spaces, detached HEADs, unavailable worktrees, nested roots, and separate repositories.
- [x] 1.2 Reconcile worktrees through the existing polling flow and retain each artifact's source in the combined view. Verify initial discovery, additions and removals during polling, and deduplication of explicitly opened worktrees in model tests.

## 2. Conflict detection

- [x] 2.1 Derive requirement and scenario operations with source locations from active deltas and their main specs. Verify parsing of scenario body edits and removals, rename endpoints, and fenced examples while running the existing count and validation tests.
- [x] 2.2 Detect conflicts and overwrite warnings across active deltas. Cover both same-checkout and cross-worktree examples in tests, including competing additions and renames, different scenarios in a replacement block, different requirements, and proposal-only or archived changes.
- [x] 2.3 Compare worktree contents against their shared Git ancestor to detect direct edits and deletions and recognize inherited drafts. Use Git fixture tests for committed and working-tree edits, deletion versus a pending delta, identical and divergent inherited drafts, unavailable baselines, and inaccessible sources.

## 3. Terminal view and navigation

- [x] 3.1 Render combined Changes and Specs with origin labels and show consistent counts in the repository header, affected rows, and Problems tab. Verify one conflict is counted once across both changes and the spec, and that resolving the overlap updates the indicators after refresh.
- [x] 3.2 Add keyboard and mouse navigation to both sources of a conflict. Verify that opening a delta uses the correct worktree and that a deleted spec opens its deletion diff even when the file is absent.
- [x] 3.3 Use the final directory name when the main view is too narrow and allow full wrapped paths in the `x` Session Switcher. Add UI tests for duplicate directory names, narrow and short terminals, path wrapping, and selecting a wrapped row.
- [x] 3.4 Update the README and in-app Help with the combined view and conflict navigation. Verify that the documented paths and controls match the rendered UI.

## 4. Integration verification

- [x] 4.1 Exercise the viewer with linked worktrees that edit the same scenario and delete a spec targeted by a pending change. Use `ttyd` in a browser when available. Verify the markers, navigation, live clearing, and full `x` paths from a checkout path containing spaces.
- [x] 4.2 Run `gofmt -l .`, `go vet ./...`, and `go test -race ./...`. Verify formatting is clean and the checks pass.
