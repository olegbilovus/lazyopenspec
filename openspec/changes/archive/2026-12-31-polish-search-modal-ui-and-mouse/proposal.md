# Proposal

## Why

The `Ctrl+F` repository Search modal currently stands out from the rest of the TUI overlays (`Theme Picker`, `Session Switcher`, `Link Picker`, `Help`): it paints the entire selected row with a hardcoded `#000000` on `#FFD700` banner while leaving matched substrings inside result excerpts unhighlighted, prints an unstyled raw-text footer without responsive hint fitting, and short-circuits all mouse wheel and click events. Bringing Search up to visual and mouse parity makes repository search feel cohesive across all eight themes (including OLED black mode) and usable with both keyboard and mouse.

## What Changes

- **Theme-consistent `painter` rows & matched-span excerpt highlighting**: Render Search result rows using the active theme's `painter` (`th.selBg` + accent `▌` cursor bar, styled item/artifact/branch labels, italic empty/loading states, and `i of N` box counter) rather than a hardcoded yellow banner across the full selected row. Highlight only the matched substring inside each result's excerpt (on both selected and unselected rows) with high-contrast styling and underline fallback for `NO_COLOR`/ASCII profiles, while preserving the existing main-pane match highlight.
- **Styled responsive modal footer**: Replace the raw-text Search footer with `th.key`/`th.keyDesc` hints fitted through `fitModalHints` (`↑/↓ move`, `enter/click open`, `esc close`), keeping whole tokens readable at 60×16 without mid-token clipping.
- **Mouse wheel, row click & click-outside dismissal**: Track Search scroll offset (`offset`) cleanly alongside `cursor`, route mouse wheel events over the open Search modal to move/scroll results, open the clicked result row on left-click, dismiss Search on left-click outside the modal bounds, and add `pgup`/`pgdown` paging inside the Search modal.
- **Overlay exclusivity & resize clamping**: Close other overlays when opening `Ctrl+F` Search and clamp Search cursor/offset on `WindowSizeMsg`.

## Capabilities

### New Capabilities

_(none)_

### Modified Capabilities

- `tui-search-and-filter`: Specify theme-consistent Search modal row styling with inline matched-substring highlighting, responsive styled modal footer hints, and mouse wheel, row-click, outside-click, and `pgup`/`pgdown` interactions.

## Impact

- **Keyboard shortcuts**: No global shortcuts added or changed. Inside the open Search modal, `pgup`/`pgdown` page through results alongside `up`/`down`, `enter`, and `esc` without interfering with `textinput` editing.
- **CLI flags**: None added or changed.
- **Cross-platform behavior (macOS, Linux, Windows)**: Pure Bubble Tea v2 rendering and mouse event routing; no OS-specific APIs or filesystem changes. Works identically across macOS, Linux, and Windows terminals, including `NO_COLOR`/ASCII fallback profiles and OLED pure-black mode.
- **Out of scope**:
  - In-document `/` find or `n`/`N` match stepping (tracked separately as UX2).
  - Regex/fuzzy query syntax or modifying files in `openspec/` (strictly preserving the read-only viewer model).
- **Affected code & docs**: `internal/ui/search.go`, `internal/ui/model.go`, `internal/ui/model_mouse.go`, `internal/ui/search_test.go`, `README.md`, and `docs/fork-changes.md`.
