# Proposal

## Why

During deep reading of spec and proposal diffs in the main pane, two reading ergonomics issues create unnecessary friction: long diff lines currently break mid-word at character boundaries, making prose diffs harder to scan, and clicking a `‹` or `›` overflow arrow on a narrow tab bar only advances by a single tab instead of revealing hidden tabs off that edge. Fixing both improves day-to-day reading and navigation of multi-artifact changes without altering the viewer's keyboard model or read-only guarantees.

## What Changes

- **Word-boundary soft-wrapping in GitLab MR diffs**: Wrap long diff lines at whitespace boundaries (flush-left continuations) while keeping inline word-diff highlights intact across span boundaries. Move oversized single tokens that exceed the content width onto a fresh row before falling back to grapheme-level wrapping.
- **Exact unwrapped clipboard copy across word-wrapped diff rows**: Preserve unwrapped single-line clipboard copy (for both mouse drag and keyboard `V` selection) without leaking right-hand background padding spaces into joined lines, while retaining the exact break whitespace and blank source lines.
- **Direct hidden-tab jumps on `‹` / `›` overflow clicks**: Clicking `›` jumps directly to and activates the first hidden tab off the right edge (`tabs[hi]`), and clicking `‹` jumps directly to and activates the first hidden tab off the left edge (`tabs[lo-1]`), sliding the visible tab window immediately. Mouse wheel scrolling over the tab bar and `[`/`]` keys continue stepping one tab at a time.

## Capabilities

### New Capabilities
<!-- None; all changes refine existing TUI navigation and diff rendering behavior. -->

### Modified Capabilities
- `tui-navigation-and-layout`: Update `GitLab MR-style diff rendering` and `Soft-wrapped diff rows copy as one line` for word-boundary soft wrapping with grapheme fallback and padding-free unwrapped copy; update `Artifact and pending-delta file tabs` so clicking `‹`/`›` overflow arrows jumps to the first hidden tab off that edge while tab-bar wheel scrolling continues cycling one tab at a time.

## Impact

- **Affected code**: `internal/ui/diffrender.go`, `internal/ui/selection.go`, `internal/ui/mainpane_header.go`, and unit tests in `internal/ui/diffrender_test.go`, `internal/ui/diffselection_test.go`, `internal/ui/keyboard_selection_test.go`, and `internal/ui/tabs_test.go`.
- **Keyboard shortcuts & CLI flags**: No CLI flags or keyboard shortcuts change (`[`/`]`, `d`, `D`, `V`, `y`, and tab-bar wheel scrolling keep their existing behavior).
- **Cross-platform behavior**: Pure in-memory rendering and mouse-hit logic using the existing width-method abstraction (`WcWidth` / `GraphemeWidth`); identical across macOS, Linux, and Windows.
- **Out of scope**: No file mutations or changes to the strictly read-only viewer model; no breaking on punctuation (`/` or `-`), no hanging-indent continuations, and no independent tab-strip scroll offset separate from the active tab.
