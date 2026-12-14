## Why

lazyopenspec shows what agents are writing but not whether it is *valid*. A delta requirement without `SHALL`/`MUST` or a `#### Scenario:`, a `MODIFIED` header that matches nothing in the main spec, or an empty `design.md` all look fine in the viewer and only fail later in `openspec validate` or `openspec archive`. People leave this tool open in a split precisely to catch problems early while agents work, so it should surface them.

CLI-style validation on its own would be noisy: any change in its first minutes (proposal only, no deltas yet) "fails" `openspec validate`. The viewer needs to report real defects in files that exist and stay quiet about work that is merely incomplete.

## What Changes

- Add a read-only validation pass over the in-memory snapshot that produces a list of problems (level `error` or `warning`, file, line, message) for active changes and main specs.
- Lifecycle-aware reporting: only files that exist are checked. A missing `design.md`, `tasks.md`, or delta is never a problem (the `○` header chips already show it). A change with no deltas yet reports nothing.
- Rules follow the OpenSpec CLI (see `docs/openspec-format.md` §8), including the checks the CLI only performs at archive time: a `MODIFIED`, `REMOVED`, or `RENAMED` FROM name that is not in the main spec, or an `ADDED` / `RENAMED` TO name that already is.
- Add a clickable `✗ N` chip to the change and main-spec headers, and a per-item `Problems` tab in the main pane listing each problem with its `file:line` and message. Selecting a problem switches to that file's tab (no scroll-to-line in this version).
- Mark rows in the Changes and Specs lists with the same glyph and problem count (`✗3`, `!1`) so problems can be found without opening each item.
- Show a total problem count in the top header, and change the "N ready to archive" count to mean tasks complete **and** no errors.
- Document the new chip and tab in the help legend and README.

## Capabilities

### New Capabilities
- `openspec-validation`: the problem rules, their levels, lifecycle-aware scoping (existing files only), CLI parity, and the guarantee that validation never shells out to the `openspec` CLI or writes to disk.

### Modified Capabilities
- `tui-navigation-and-layout`: the file-tab requirement gains a `Problems` tab and `✗`/`!` chip click target; new behavior for the header problem count and the "ready to archive" definition; the help legend documents the chip.

## Impact

- **Code**: new `internal/spec` validation code and a `Problems` field on `Snapshot` computed inside `Load`; `internal/ui` changes in the change/spec header rows, tab model, top header stats, and help legend. `docs/openspec-format.md` gains a short note on viewer-side validation parity.
- **Keyboard shortcuts**: none added or changed. The chip and tab are reached with the existing mouse clicks and `[` / `]`.
- **CLI flags / config**: none.
- **Cross-platform**: pure Go on in-memory strings, no new path handling beyond the existing slash-normalized relative paths. No behavior differs between macOS, Linux, and Windows.
- **Performance**: validation reuses content already loaded for each snapshot and runs inside the existing load command, off the UI thread.
- **Tests**: unit tests for each rule, plus a parity test that compares results against `openspec validate --all --json` on `testdata/fixture`, skipped when the CLI is not installed (the CLI is a test oracle only, never a runtime dependency).

### Out of scope

- Archived changes (their deltas have already been applied).
- Any write or auto-fix action. The viewer stays strictly read-only.
- A project-wide problems overlay and scroll-to-line in the rendered document. These are follow-ups.
- Problem events in the Activity feed.
- Running or depending on the `openspec` CLI at runtime.
