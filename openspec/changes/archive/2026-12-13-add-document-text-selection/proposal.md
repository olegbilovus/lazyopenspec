# Proposal

## Why

Users viewing specs, proposals, tasks, or diffs in `lazyopenspec` cannot currently select and copy text with the mouse because Bubble Tea mouse capture intercepts drags, and native terminal selection grabs adjacent list panels and borders in multi-pane layouts. Adding in-app mouse drag selection inside the document viewport lets users copy clean plain text directly from any viewed document without breaking mouse navigation or layout chrome.

## What Changes

- Add in-app left-click-and-drag text selection clipped strictly to the main pane document viewport (both rendered markdown view and `d` diff view).
- Auto-copy the selected plain text (ANSI stripped, trailing line padding trimmed) to the clipboard on mouse button release, while keeping the selection highlighted until cleared by a subsequent click, `esc`, or view refresh.
- Add `y` to copy/re-copy the active selection, and update `esc` so it clears an active selection before returning focus from the main pane to the driving list panel (`ctrl+c` continues to quit).
- Show brief copy feedback (e.g., `Copied N lines` / `Copied N chars`) in the footer after copying.
- Cancel any active selection automatically whenever the viewed document updates (live agent edits), or when switching target, tab, diff mode, or resizing the terminal.
- Support cross-platform clipboard copying via Bubble Tea v2's OSC 52 (`tea.SetClipboard`) plus best-effort native OS clipboard fallback (`clip` on Windows, `pbcopy` on macOS, `wl-copy`/`xclip`/`xsel` on Linux).

### Out of Scope

- Any mutation or editing of files in `openspec/` (the viewer remains strictly read-only).
- Keyboard-driven visual selection mode (e.g., vim visual mode).
- Double-click word selection or triple-click line selection.
- Text selection inside the four side list panels (`Changes`, `Specs`, `Archive`, `Activity`).

## Capabilities

### New Capabilities

### Modified Capabilities
- `tui-navigation-and-layout`: Add document viewport mouse drag selection, auto-copy on release with clipboard fallback and footer feedback, `y` copy and `esc` selection-clear behavior, selection cancellation on live document updates, and updated help overlay / footer hints.

## Impact

- **Code:** Primarily `internal/ui` (`model.go`, `mainpane.go`, `render.go`, `theme.go`, plus a new selection/clipboard helper and unit tests in `internal/ui`).
- **Keyboard shortcuts:** Adds `y` (copy active selection); updates `esc` in the main pane to clear an active selection before returning to the list; leaves `ctrl+c` unchanged (quit).
- **CLI flags:** None.
- **Cross-platform (macOS, Linux, Windows):** Uses OSC 52 via `tea.SetClipboard` across all platforms and terminals (including SSH/tmux), supplemented by native OS clipboard commands (`pbcopy`, `wl-copy`/`xclip`/`xsel`, `clip`) without adding external Go dependencies.
- **Dependencies:** None (reuses `charm.land/bubbletea/v2`, `charm.land/lipgloss/v2`, and `github.com/charmbracelet/x/ansi`).
