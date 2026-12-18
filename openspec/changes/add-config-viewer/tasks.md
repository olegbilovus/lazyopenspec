# Tasks

## 1. Loader: config content

- [ ] 1.1 Replace the path-only snapshot config with a value holding path, file name, content, and mod time. Prefer `config.yaml`, then `config.yml`, and drop `project.md`. Read it through the fingerprinted file loader so unchanged files are not re-read; an unreadable or non-regular file means no config. Verify with `internal/spec/load_test.go` cases: content and mod time loaded, `config.yml` fallback, both extensions present, `project.md` alone gives no config, unreadable config (non-Windows), and unchanged config not re-read on a poll that touches other files.
- [ ] 1.2 Update the loader fixtures and parity tests that referenced `project.md` or the config path, and update `docs/openspec-format.md` (config files, `project.md` no longer used by the viewer). Verify `go test ./internal/spec/...` passes.

## 2. Activity events for config

- [ ] 2.1 Export the reserved config ID from `internal/spec` and emit created, edited, and removed `ItemSpec` events for the config in `Diff`, with `Rel` set to the file name. Verify with `internal/spec/diff_test.go` cases for create, edit, remove, and unchanged config, and that no event is emitted for configs of other snapshots.
- [ ] 2.2 Make Activity resolve the reserved ID: version content lookup (`snapshotFileContent`), `resolveEvent`/`peekEvent`/`followEvent`, and step and total diffs (no delta projection). Startup seeding stays unchanged. Verify with `internal/ui/activity_test.go` cases: edit gives `v1`+`v2`, step diff shows the change, `enter` jumps to the config row, removed config keeps focus in Activity, follow mode selects the row, and the config is not seeded at startup.

## 3. Specs list row and main pane

- [ ] 3.1 Add the single list-index helper and route `count`, `idAt`, `target`, `renderRow`, mouse hit-testing, and selection restore through it, with the reserved ID at index 0 when a config exists. Verify with `internal/ui/model_test.go` cases: row first, `g`/`G`/`j`/`k` and click behavior, footer `1 of N`, config-only list (no empty text), no-config list unchanged, and selection falls back to the nearest row when the config disappears.
- [ ] 3.2 Render the config row (file name, freshness dot, `M`/`+` mark, no requirement or delta or problem or conflict markers) and the main pane for it: one tab named after the file, a header with file name and edited time, and no `Problems` tab. Verify with render and `internal/ui/tabs_test.go` cases, including `d` diff via git status, `e` editor path, scroll memory across a live edit, and zero validation indicators for malformed content.
- [ ] 3.3 Verify Help legend and layouts: the config row is correct in portrait and squashed layouts, and the Help text mentions the config row. Verify with `internal/ui/responsive_test.go` cases at narrow and short sizes.

## 4. Combined worktree view

- [ ] 4.1 In `combineWorktrees`, take the config only from the active session, exempt the reserved ID from branch qualification and conflict indexing, and ignore other members' configs. Verify with `internal/ui/worktrees_test.go` cases: two linked worktrees with configs give one row and no branch label, another worktree's config edit yields no row, Activity entry, or conflict marker, and an opened checkout without a config shows none.

## 5. Docs and integration

- [ ] 5.1 Update `README.md` ("What it shows" and Specs row), `docs/fork-changes.md`, and the in-app Help text for the config row. Verify the text matches behavior by reading the rendered Help overlay in a test snapshot.
- [ ] 5.2 Run `gofmt`, `go vet ./...`, and `go test -race ./...`. Verify all pass.
- [ ] 5.3 When `ttyd` is available, do a browser-based check: create a temp repo with fake OpenSpec artifacts, a `config.yaml`, and one linked Git worktree, launch the built viewer through writable loopback `ttyd` at 1280 × 720, and verify (a) the `config.yaml` row is first in Specs and opens as one YAML tab, (b) editing the file on disk updates the main pane and adds a `v1`/`v2` Activity entry that `enter` jumps back to the config row, (c) `d` shows its diff, (d) the linked worktree's config does not appear, and (e) deleting the file removes the row. Stop `ttyd` and delete the temp directories afterwards. If `ttyd` is not installed, record that the check was skipped.
