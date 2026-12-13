# Proposal

## Why

The main pane header displays both artifact status chips / pending delta names (row 3) and file/delta tabs (row 4: `proposal.md`, `design.md`, `tasks.md`, `Δ <capability>`, `spec.md`, `Δ <change-id>`), but clicking them currently only focuses the main pane without switching to the clicked file. Making both header rows directly clickable (plus allowing mouse-wheel cycling on the tab bar) makes switching between artifacts and pending deltas immediate and intuitive.

## What Changes

- Make every visible tab on row 4 (the tab bar) clickable with the left mouse button to switch directly to that artifact or delta spec (`proposal.md`, `design.md`, `tasks.md`, `Δ <capability>`, `spec.md`, `Δ <change-id>`, or custom `.md` tabs), and make `‹` / `›` overflow arrows clickable to cycle hidden tabs.
- Allow mouse-wheel scrolling directly over row 4 (the tab bar) to cycle previous/next tabs while keeping wheel scrolling over the document viewport scrolling document content.
- Make row 3 header controls clickable:
  - On Changes and Archive: left-clicking a present `✓ proposal`, `✓ design`, or `✓ tasks` chip opens that artifact; clicking `✓ specs` opens the first delta tab (or cycles to the next delta tab if already viewing a delta); clicking a missing `○` chip does nothing.
  - On Main Specs: left-clicking any change ID inside `Δ pending: <change-1>, <change-2>` opens that change's `Δ <change-id>` tab.
- Clicking a row 3 or row 4 target focuses the main pane, clears any active document selection (without starting a drag), exits Activity historical-version view to show the live file, and preserves `d` diff mode if enabled.

### Out of Scope

- Opening files in an external editor on click (external editing remains `e`).
- Mutating files in `openspec/` (strictly read-only).
- Tab reordering, closing, or right-click context menus.

## Capabilities

### New Capabilities

### Modified Capabilities
- `tui-navigation-and-layout`: Update `Artifact and pending-delta file tabs` to cover left-clicking row 4 file/delta tabs and `‹`/`›` overflow arrows, mouse-wheel tab cycling on row 4, and left-clicking row 3 status chips (`✓ proposal`, `✓ design`, `✓ specs`, `✓ tasks`) and pending delta names (`Δ pending: ...`).

## Impact

- **Code:** `internal/ui/mainpane.go`, `internal/ui/model.go`, `README.md`, and unit tests in `internal/ui/`.
- **Keyboard shortcuts:** None (`[` / `]` cycling unchanged).
- **CLI flags:** None.
- **Cross-platform (macOS, Linux, Windows):** Uses existing Bubble Tea v2 `MouseClickMsg` / `MouseWheelMsg` and `lipgloss.Width` display-cell measurements; works identically across platforms and layouts (landscape, portrait, zoomed).
- **Dependencies:** None.
