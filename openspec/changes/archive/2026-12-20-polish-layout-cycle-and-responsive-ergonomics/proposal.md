# Proposal

## Why

Three layout and responsive ergonomics rough edges remain when resizing, browsing small repositories, or using overlays in compact terminals: pressing `v` permanently pins portrait or landscape with no way to return to `auto` and no mode feedback; normal-height sidebar allocation dumps all surplus blank rows onto the focused list (causing empty/1-item panels to consume most of the sidebar and making panels jump vertically whenever focus moves); and narrow `60×16` modals clip their bottom key-hint lines mid-token (`1-9…`, `esc/t ca…`), hiding key actions. Addressing all three makes layout switching predictable, keeps the sidebar balanced and focus-stable, and keeps overlay actions discoverable at every terminal size.

## What Changes

- **Context-aware 3-state `v` layout cycle with transient footer notice**: Pressing `v` cycles through pinned portrait, pinned landscape, and `auto` (always flipping layout on the first press from `auto`, flipping back on the second press, and returning to `auto` on the third), displaying a brief right-aligned footer notice (`Layout: portrait`, `Layout: landscape`, or `Layout: auto`) and updating the `?` Help entry for `v`.
- **Proportional, focus-stable sidebar surplus distribution**: When all four list panels already fit their items at normal sidebar height, distribute surplus vertical rows proportionally by panel share (`35 / 25 / 15 / 25`) instead of dumping all surplus onto the focused panel, eliminating giant blank focused boxes and vertical layout jumps on focus changes (`1`–`4`, `0`, `enter`, `esc`).
- **Whole-hint priority fitting in narrow modal footers**: Fit whole key hints in priority order on the Session Switcher (`enter switch`, `a add dir`, `d close`, `esc/x close`) and Theme Picker (`enter apply`, `1-7 pick`, `esc/t cancel`) overlays so narrow terminals (such as `60×16`) never truncate hints mid-token or hide core actions while wide terminals continue showing all hints.

## Capabilities

### New Capabilities
<!-- None; all changes refine existing TUI layout, sidebar sizing, and modal footer rendering. -->

### Modified Capabilities
- `tui-navigation-and-layout`: Update `Portrait vertical stack layout` (`v` 3-state cycle and transient footer feedback), `Panel squashing and main pane zoom` (proportional, focus-stable surplus distribution at normal sidebar height), `Session switcher overlay and session management` (whole-hint priority fitting on narrow terminals), and `Built-in color themes and live-preview Theme Picker` (whole-hint priority fitting on narrow terminals).

## Impact

- **Affected code**: `internal/ui/model.go`, `internal/ui/model_key.go`, `internal/ui/render_status.go`, `internal/ui/render_help.go`, `internal/ui/layout.go`, `internal/ui/session.go`, `internal/ui/theme_picker.go`, and tests in `internal/ui/model_test.go`, `internal/ui/responsive_test.go`, `internal/ui/session_test.go`, and `internal/ui/theme_test.go`.
- **Keyboard shortcuts & CLI flags**: No CLI flags change (`--portrait auto|always|never` keeps exact semantics). `v` retains its binding and now cycles through all three layout states (returning to `auto` on the third press) instead of only alternating between pinned portrait and pinned landscape.
- **Cross-platform behavior**: Pure in-memory Bubble Tea layout, timer, and width math; behaves identically across macOS, Linux, and Windows.
- **Out of scope**: No file mutations or changes to the strictly read-only viewer model; no changes to squashed/compact portrait height thresholds (`minNormal`, `minTallSquash`, `portraitAutoMaxWidth = 84`); no persistent status badge in the top header for layout mode.
