# Proposal

## Why

`openspec/config.yaml` carries the project's schema, `context`, and per-artifact `rules`, yet the viewer only remembers its path and never shows it. Users following agents have to leave the TUI to see which rules an agent is working under or to notice when someone edits them.

## What Changes

- Add one sticky row at the top of the Specs list (`[2]`) that opens the project config (`openspec/config.yaml`, or `openspec/config.yml`) in the main pane. It stays above every spec and is not affected by scrolling order or sorting.
- The main pane shows the config like a spec: a header (file name and edited time), one YAML tab, per-view scroll memory, `d` git diff, `e` external editor, and mouse/keyboard text selection.
- The row is absent when no config file exists. Legacy `openspec/project.md` is no longer recognized as the project config.
- The loader reads the config file's content (not only its path) and keeps it in the snapshot, with the same stat-based change detection as other files.
- Config edits appear in Activity as a grouped file entry with `v1..vN` versions and `d`/`D` diffs; `enter` on that entry jumps to the config row.
- In a combined multi-worktree view, only the opened checkout's config is shown. It is never duplicated per branch and takes no part in conflict detection.
- No validation: no problem chip, marker, or `Problems` tab for the config, and it does not count toward error totals.
- No new keybindings and no new CLI flags. Existing `1`-`4`, `j`/`k`, `enter`, `d`, `e`, `[`/`]` behave as they do for specs.

### Out of scope

- Parsing or validating config fields, or schema-aware rendering of `context` and `rules`.
- Any write path: the config is read-only. `e` stays the existing user-initiated external-editor launch.
- Showing configs of other linked worktrees, or the user-level or global OpenSpec config.
- Seeding Activity with the config at startup (edits are recorded like other files).
- A fifth panel, an overlay, or a new shortcut for the config.

### Cross-platform notes

Behaviour is identical on macOS, Linux, and Windows. The config is read through the same fingerprinted file loader as specs, so atomic temp-file renames and Windows path handling follow the existing code paths.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `tui-navigation-and-layout`: Specs list gains a sticky config row and the main pane shows the config like a spec.
- `openspec-parsing`: the loader reads config content and accepts `config.yml`; legacy `project.md` is dropped as a config source.
- `live-polling-and-activity`: config edits become Activity events with versioned history and jump back to the config row.
- `worktree-conflicts`: the combined worktree view shows a single config from the opened checkout and excludes it from conflict detection.

## Impact

- `internal/spec`: snapshot model and inventory/loader (`model.go`, `inventory.go`, `file_loader.go`), snapshot diffing (`diff.go`), and the parsing fixtures and tests.
- `internal/ui`: Specs list indexing and rendering (`model_snapshot.go`, `render_list.go`, `mainpane.go`, `mainpane_header.go`), Activity seeding and resolution (`activity.go`, `model_events.go`), and the combined worktree view (`worktrees.go`).
- `docs/openspec-format.md`, `README.md` "What it shows", and the in-app Help legend.
- No new dependencies. The viewer remains read-only and does not shell out to `openspec`.
