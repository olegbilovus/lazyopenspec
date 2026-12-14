# Design

## Context

See [proposal.md](proposal.md) for motivation and [specs](specs/tui-navigation-and-layout/spec.md) for required behavior.

Selection today is purely screen-based: `syncMain()` / `syncMainActivity()` store the rendered content as `docLines []string`, and `applySelection` / `extractSelection` in `internal/ui/selection.go` highlight and copy display-column ranges of those lines after stripping ANSI. `renderGitLabDiff` (`internal/ui/diffrender.go`) builds each diff row as `gutter ("%4s %4s │ ") + sign ("+ "/"- "/"  ") + code + padding`, soft-wraps long lines via `wrapSpans`, and emits chrome rows (header bar, `─` rule, `@@` hunk bars). None of that structure survives into `docLines`, so selection cannot tell chrome from code.

Two diff render paths exist: `renderGitLabDiff` (used by both the git `d` diff and Activity diffs) and the plain `colorDiff` fallback for unparsable diffs, which prints raw unified-diff lines with no gutter.

## Goals / Non-Goals

**Goals:**
- Highlight and copy exactly the code text of diff rows, with one source line copied as one line.
- Keep highlight and copy in agreement: what is highlighted is what is copied.
- Leave markdown and plain-fallback selection behavior untouched.

**Non-Goals:**
- Copying from the parsed diff model instead of the screen (would preserve tabs and trailing whitespace, but needs a second column-to-source mapping).
- Fixing markdown chrome (glamour margins, bullets, table borders).

## Decisions

### 1. Renderer emits per-row metadata next to the rendered rows
`renderGitLabDiff` additionally returns one `rowMeta` per output row: `kind` (chrome vs. code), `start` (display column where code text begins: gutter width plus the 2-column sign, where the gutter width is 0 when the renderer hides the gutter on narrow panes), and `cont` (true for a soft-wrap continuation row). The model stores `docRows []rowMeta` beside `docLines`; it is `nil` for markdown, messages, and the `colorDiff` fallback, and `nil` means "every row is code with `start = 0`", which reproduces current behavior exactly.

- **Why:** the renderer is the only place that knows the layout, so recording it there is exact and cannot drift from the rendering. Both git and Activity diffs go through one function, so one change covers both.
- **Alternative considered:** regex-stripping the gutter at copy time. Rejected: code lines can look like gutters, and the highlight would still cover the gutter.

### 2. Selection clamps to the code region of each row
Both `applySelection` and `extractSelection` take the row metadata. For each row in the selected line range: chrome rows are skipped (no highlight, no text, no blank line); for code rows the selected column range `[c0, c1)` is raised to `max(c0, start)`, and the row contributes nothing if the clamped range is empty. A drag anchored in the gutter therefore starts at the first code character, matching the "snap" scenario with no special mouse handling: the anchor/head coordinates stay screen-based and only the derived range is clamped.

- **Why:** keeps mouse handling, scrolling, and auto-scroll untouched; the change lives in the two pure functions that already have unit tests.

### 3. Rejoin soft-wrapped rows with no separator
When assembling copied text, a code row with `cont = true` is appended to the previous contributed row without `"\n"`. Per-row trailing-space trimming is applied only to the final piece of a joined line, so interior wrap points do not lose real spaces; leading padding is already excluded by the `start` clamp.

- **Why:** the wrap is a display artifact of pane width; the clipboard should match the source line.
- **Caveat:** a wrap that falls exactly on a space leaves that space at the end of the earlier row. The `wrapSpans` splitter breaks on cell count, not on whitespace, so the space stays in the earlier row's text and is preserved by the join rather than trimmed.

### 4. Plain fallback and markdown unchanged
`docRows == nil` selects the existing code path. The `colorDiff` fallback keeps copying its raw `+`/`-` prefixed lines, since that view has no gutter and is already plain unified-diff text.

### 5. Clear the selection on release when there is nothing to copy
`selection.hasRange()` compares raw screen anchor/head positions, so after Decision 2 a drag confined to a gutter or chrome rows still reports a range while highlighting and copying nothing. `esc`, `y`, and the footer hints all key off `hasRange()`, so an invisible "active" selection would show `y copy · esc clear`, make `y` a silent no-op, and make the first `esc` clear something the user cannot see.

On release, `handleRelease` asks for the text the selection would copy (a small `selectedText()` helper shared with `copySelection`). When it is empty, the selection is cleared and no copy command is returned; otherwise it highlights and copies as before. This replaces the previous `!hasRange()` check, which is subsumed: a plain click has no range and therefore no text.

- **Why:** one decision point at the only moment a drag becomes a "committed" selection, with no changes to `hasRange()` or to the mouse-down/motion handling. Highlight, copy, footer, `esc`, and `y` then all agree because the selection either has copyable text or does not exist.
- **Alternative considered:** make `hasRange()` content-aware by passing it the row metadata. Rejected: it is called from `esc`, `y`, the footer, and rendering, so it would couple all of them to document layout and make mid-drag state depend on the document.
- **Behavior change outside diffs:** a markdown drag over only blank cells previously stayed selected (highlighting blank cells); it now clears on release. This is deliberate and consistent with the spec change.

## Risks / Trade-offs

- **Stale metadata after re-render** → `docRows` is set in the same two places as `docLines` (`syncMain`, `syncMainActivity`), and selection is already cleared whenever the content key changes, so the two cannot disagree.
- **Narrow terminals (gutter hidden below 26 columns)** → `start` is computed from the same `showGutter`/`signW` values the renderer uses, so it is correct in both layouts; covered by a test at a narrow width.
- **Tabs copy as four spaces** → accepted limitation, recorded as out of scope in the proposal.
- **Wide characters straddling the `start` boundary** → `start` is a gutter/sign boundary and the gutter is ASCII plus `│`, so no wide rune can straddle it; clamping uses the existing `ansi.Cut` column math.
