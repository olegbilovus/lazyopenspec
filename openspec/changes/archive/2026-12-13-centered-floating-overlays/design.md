# Design

## Context

`render()` in `internal/ui/render.go` already composites the `t` Theme Picker as a centered floating modal over the live UI via `overlayAt(bg, modal, bodyW, bodyH, x, y, modalW)`, whereas `x` (Session Switcher) and `?` (Help) still replace `body` full-screen and `?` renders a static non-scrollable string that clips on short terminals. See `proposal.md` for motivation.

## Goals / Non-Goals

**Goals:**
- Render `x` (Session Switcher), `t` (Theme Picker), and `?` (Help) consistently as centered floating modals over the live UI using `overlayAt`.
- Support click-outside dismissal on all three centered modals.
- Make `?` Help vertically scrollable via keyboard and mouse wheel, with a scroll indicator in the modal border footer when content overflows.

**Non-Goals:**
- Changing the `t` Theme Picker behavior or adding search/filtering inside Help or Session Switcher.

## Decisions

1. **Centered `x` Session Switcher modal (`sessionModalRect()` in `internal/ui/session.go`)**
   - Size cleanly around content while leaving live UI context visible:
     - `mw`: up to `min(104, g.body.w-4)` (when `g.body.w > 8`, else `g.body.w`) so long repo paths + last-activity details stay spacious without eating the full 150-col screen.
     - `mh`: dynamic based on `len(m.sessions)` + chrome (min 8 rows, capped at `min(len(m.sessions)+6, max(g.body.h-2, 1))`, or +1 when `addingSession` is true).
   - `sessionListHeight()` computes rows from `sessionModalRect().h` instead of `g.body.h`.
   - `handleSessionClick(mouse)`: uses `r := m.sessionModalRect()`. Clicking outside `r` closes the Session Switcher (`m.closeSessionsOverlay()`). Clicking inside `r` maps `row := mouse.Y - (r.y + 2)` to switch sessions (unchanged when `addingSession` is false).

2. **Centered scrollable `?` Help modal (`helpModalRect()` + `helpOffset` in `internal/ui/render.go` and `internal/ui/model.go`)**
   - Add `helpOffset int` on `Model`, reset to `0` on `openHelpOverlay()` and clamped on terminal resize (`clampHelpOffset()`).
   - `helpLines()` returns the ordered `[]string` of help lines (blank + keybinding rows + blank + legend) so `helpModalRect()`, scrolling, and rendering all share the exact line count.
   - `helpModalRect()` sizes to `mw = min(84, g.body.w-4)` (when `g.body.w > 8`, else `g.body.w`) and `mh = min(len(lines)+4, g.body.h)` (top border + visible lines + blank + hint footer + bottom border).
   - When `len(lines) > visibleH`, show scroll status in the modal's bottom border (e.g., `1-16 of 26`) and render a `j/k scroll  esc/? close` hint line at the bottom of the modal body.
   - `handleHelpKey(msg)`:
     - `ctrl+c` → `tea.Quit`
     - `esc`, `?`, `q` → close help (`m.showHelp = false`)
     - `j`/`down`, `k`/`up`, `g`/`home`, `G`/`end`, `ctrl+d`/`pgdown`/`J`, `ctrl+u`/`pgup`/`K` → scroll `helpOffset` clamped to `[0, max(len(lines)-visibleH, 0)]`.
   - `handleHelpWheel(delta)`: scrolls `helpOffset` by `delta * scrollStep` (clamped).
   - `handleHelpClick(mouse)`: clicking outside `helpModalRect()` closes help; clicking inside leaves it open.

3. **Unified overlay composition in `render()`**
   - Always render the underlying `body` (panels + main pane, or zoomed main pane) first.
   - Then composite whichever single active modal is open (`m.showThemes`, `m.showSessions`, or `m.showHelp`) via `overlayAt`.
   - Opening any overlay (`openThemesOverlay`, `openSessionsOverlay`, `openHelpOverlay`) closes the other overlays cleanly (reverting theme preview if `showThemes` was open).

## Risks / Trade-offs

- **Existing `?` tests expecting any key to close help:** Check all tests in `internal/ui/` for `?` dismissal expectations (e.g., `TestViewFitsTerminal` already uses `"esc"` and `selection_test.go` checks help text). Update any test that relied on a random key closing `?`.
- **Tiny terminals (`1×1`, `3×2`, `20×5`):** Clamp `mw`, `mh`, `visibleH`, and `helpOffset` safely so `box()` + `overlayAt()` never panic or exceed terminal bounds.
