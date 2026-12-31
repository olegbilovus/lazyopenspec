# Proposal

## Why

Three everyday TUI workflows currently carry unnecessary friction: clearing an active `/` list filter requires re-entering `/` and deleting the text manually because `Esc` does nothing on a focused list panel; the landscape sidebar width is locked to a fixed 38% (`clamp(width*38/100, 34, 60)`), making badge-heavy rows cramped or leaving wide Markdown tables narrower than desired; and adding a repository path via `x` → `a` (`Add directory:`) requires typing full paths manually with no `Tab` directory completion. Smoothing these three interactions makes daily navigation and multi-repo management noticeably faster.

## What Changes

- **Frictionless filter clearing (`Esc` & clickable title filter badge)**:
  - Pressing `Esc` on a focused list panel (`Changes`, `Specs`, `Archive`, or `Activity`) when not editing a filter, clearing an error, or inside another mode clears that panel's active `/` filter and restores the pre-filter selection.
  - Display an interactive `/query (N) ×` filter badge in list panel titles (and compact portrait filter bars): clicking `×` clears the filter immediately, while clicking `/query (N)` focuses the panel and re-opens filter editing.
  - Advertise `esc clear` in the contextual footer whenever the focused list has an active `/` filter.
- **Resizable landscape sidebar split (`<` / `>`, `=`, and border drag)**:
  - Add `<` (shrink), `>` (grow), and `=` (reset to default) in non-zoomed landscape mode to adjust the sidebar width ratio across `25%`–`55%` (in `3%` steps), showing a brief footer notice (`Sidebar: 41%` / `Sidebar: default`).
  - Support left-click and drag on the vertical split border between the sidebar and main pane to resize smoothly in real time.
- **Filesystem `Tab` directory autocompletion in `x` → `a` (`Add directory:`)**:
  - Pressing `Tab` (or `Shift+Tab` to cycle backward) inside the Session Switcher's `Add directory:` prompt completes and cycles matching subdirectories on disk, preserving any leading `~` prefix, skipping hidden dot-directories unless `.` is typed, appending a trailing path separator on single matches so pressing `Tab` again descends further, and resetting the cycle whenever the user edits the input.
  - Advertise `tab complete` in the `Add directory:` hint line and update `?` Help, `README.md`, and `docs/fork-changes.md`.

## Capabilities

### New Capabilities

_(none)_

### Modified Capabilities

- `tui-search-and-filter`: Add `Esc` clearing of active list filters on focused list panels, clickable `/query (N) ×` title/header badges (click `×` to clear, click query to edit), and contextual `esc clear` footer hint.
- `tui-navigation-and-layout`: Add `<` / `>` / `=` keyboard sidebar split resizing (`25%`–`55%`, reset to default), mouse drag resizing on the landscape split border, and updated `?` Help entries.
- `tui-sessions`: Add `Tab` / `Shift+Tab` filesystem directory autocompletion to the `a` (`Add directory:`) prompt in the Session Switcher.

## Impact

- **Keyboard shortcuts**:
  - `<`, `>`, `=`: Adjust or reset the landscape sidebar width when not zoomed or in portrait mode (no-op otherwise; zero conflicts with existing bindings).
  - `Esc` (on a focused list panel with an active filter, after errors/selection checks): Clears that panel's `/` filter.
  - `Tab` / `Shift+Tab` (only while `Add directory:` input is active inside `x` Session Switcher): Cycles matching filesystem directories.
- **CLI flags**: None added or changed.
- **Cross-platform behavior (macOS, Linux, Windows)**:
  - Directory completion handles both `/` and `\` separators, Windows drive roots (`C:\`, `W:\`), `~` home prefixes (without unexpectedly expanding `~`), symlinks pointing to directories, and case-insensitive prefix matching on Windows/macOS (case-sensitive on Linux).
  - Sidebar resizing and clickable filter badges are pure Bubble Tea v2 layout/mouse logic with identical behavior across macOS, Linux, and Windows.
- **Out of scope**:
  - Persisting sidebar split ratio to disk or config files (strictly preserving stateless, read-only container compatibility).
  - Structured `@errors`/`@ready` list filter predicates (tracked separately under F3) or mutating any files in `openspec/`.
- **Affected code & docs**: `internal/ui/filter.go`, `internal/ui/layout.go`, `internal/ui/model.go`, `internal/ui/model_key.go`, `internal/ui/model_mouse.go`, `internal/ui/render_list.go`, `internal/ui/render_status.go`, `internal/ui/render_help.go`, `internal/ui/session.go`, new/updated tests under `internal/ui/`, `README.md`, and `docs/fork-changes.md`.
