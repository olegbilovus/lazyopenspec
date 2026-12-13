# Proposal

## Why

The `t` Theme Picker renders as a compact centered floating modal over the live UI, while the `x` Session Switcher and `?` Help overlay still replace the entire body area. In addition, the `?` Help overlay now lists 22+ keybindings plus legend and clips its bottom entries on shorter split panes (`80×24` or smaller) with no way to scroll. Unifying `x`, `t`, and `?` as centered floating modals and making `?` scrollable creates a cohesive visual language and ensures every shortcut stays readable at any terminal height.

## What Changes

- Convert the `x` **Session Switcher** into a centered floating modal composited over the live UI using the existing ANSI-aware `overlayAt` helper, with click-outside-to-close (except while typing inside `a` add-directory input, where clicking outside cancels add mode or closes cleanly).
- Convert the `?` **Help** overlay into a centered floating, **scrollable** modal over the live UI:
  - Scroll with `j`/`k`/arrows, `g`/`G`/`home`/`end`, `ctrl+d`/`ctrl+u`/`pgdown`/`pgup`, or mouse wheel, showing scroll position when content exceeds modal height.
  - Close with `esc`, `?`, `q`, or left-clicking outside the modal (`ctrl+c` still quits).
- Keep all overlays mutually exclusive (`x`, `t`, `?`) and strictly read-only.
- **Keyboard shortcut impact:** `?` Help is now dismissed by `esc`, `?`, `q`, or clicking outside (rather than any key) so navigation keys (`j`/`k`/arrows/`g`/`G`/`ctrl+d`/`ctrl+u`) scroll the help content. No CLI flags or cross-platform requirements change.
- **Out of scope:** Dragging/resizing modals, changing Theme Picker (`t`) behavior, or adding search/filtering inside Help.

## Capabilities

### New Capabilities
<!-- None — modifies existing TUI overlay behavior -->

### Modified Capabilities
- `tui-navigation-and-layout`: Render `x` Session Switcher and `?` Help as centered floating modals over the live UI with click-outside dismissal, and make `?` Help scrollable via keyboard and mouse wheel.

## Impact

- **UI (`internal/ui/session.go`, `internal/ui/render.go`, `internal/ui/model.go`):** Centered modal geometry helpers (`sessionModalRect`, `helpModalRect`), `helpOffset` scroll state and key/wheel/click handlers, ANSI compositing via `overlayAt` in `render()`.
- **Tests (`internal/ui/session_test.go`, `internal/ui/model_test.go`):** Update Session Switcher row click coordinates to `sessionModalRect()`, verify underlying UI visibility & outside-click dismissal for both `x` and `?`, verify `?` Help scrolling at short terminal heights (`80×24` and `40×10`), and verify `TestViewFitsTerminal` down to `1×1`.
- **Docs (`docs/fork-changes.md`):** Brief note on unified centered floating modals and scrollable `?` Help.
