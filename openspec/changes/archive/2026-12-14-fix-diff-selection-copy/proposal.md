# Proposal

## Why

Drag-selecting text in a diff view copies the on-screen chrome along with the code: line-number gutter (`  12   14 │ `), the `+`/`-` sign column, and any header/hunk bar rows crossed by the drag. Long source lines that the diff view soft-wraps are also copied with a spurious newline at each wrap point. The copied text is therefore not usable as the code the user meant to copy, which defeats the purpose of the in-app selection feature.

## What Changes

- In diff views (git `d` diff and Activity version diffs), treat only the code text of a diff row as selectable content. The line-number gutter and the `+`/`-`/space sign column are never highlighted and never copied; a drag that starts or ends inside them snaps to the start of the code text.
- Diff chrome rows (file header bar, divider rule, `@@` hunk bars) are not selectable: they are not highlighted and contribute nothing to the copied text when a drag crosses them.
- A source line that the diff view soft-wraps across several screen rows is copied as a single line: continuation rows are joined to the previous row without a newline.
- A drag that leaves nothing to copy (confined to a diff's gutter or chrome rows, or to blank cells in any view) no longer leaves an invisible "active" selection behind: on release the selection is cleared, nothing is copied, and the footer does not offer `y copy` / `esc clear`. This applies to markdown views too, where a drag over only blank cells previously stayed selected.
- Otherwise, rendered markdown views and plain-text diff fallbacks keep their current selection and copy behavior.

### Out of Scope

- Changing the markdown view's selection semantics (glamour left margin, list bullets, table borders remain part of the copied text).
- Copying `+`/`-` markers or producing a patch-formatted clipboard payload.
- Preserving original tab characters (the diff view renders tabs as four spaces; copied text keeps those spaces).
- Keyboard-driven selection, double/triple-click selection, or any change to the read-only viewer model.

## Capabilities

### New Capabilities

### Modified Capabilities
- `tui-navigation-and-layout`: adds diff-specific selection rules alongside "Document viewport drag selection" and "Auto-copy on release and copy feedback" (which stay valid as written): gutter, sign column, and chrome rows are excluded from highlight and copy, wrapped rows are rejoined, and a drag that selects no copyable text leaves no active selection.

## Impact

- **Code:** `internal/ui` only: `diffrender.go` (emit per-row metadata alongside rendered rows), `mainpane.go` and `session.go` (store the metadata next to `docLines`), `selection.go` and `model.go` (honor it when highlighting, snapping, and extracting; clear a selection with nothing copyable on release), plus unit tests in `internal/ui`.
- **Keyboard shortcuts:** No new or rebound keys. `y`, `esc`, and release-to-copy behave as before whenever there is selected text; after a drag that selects nothing there is no selection, so `esc` leaves the main pane on the first press instead of first clearing an invisible one.
- **CLI flags:** None.
- **Cross-platform (macOS, Linux, Windows):** No platform-specific behavior; clipboard delivery (OSC 52 plus native fallback) is unchanged.
- **Dependencies:** None.
