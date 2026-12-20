# Design

## Context

See `proposal.md` for motivation. Both changes live inside `internal/ui/`:
- `diffrender.go` wraps `[]diffx.Span` per diff line using `wrapSpansWithMethod` (currently grapheme-by-grapheme) and pads each display row to full terminal width with `lineSt.Render(strings.Repeat(" ", pad))`, recording `rowMeta{chrome, start, cont}` for `selection.go` and `keyboard_selection.go`.
- `mainpane_header.go` computes the visible tab slice `[lo, hi)` around the active tab in `tabWindowRange`, builds click hit-boxes in `tabBarLayout`, and dispatches clicks in `clickMainHeader`.

Because `extractSelectionWithMethod` currently slices wrapped diff rows up to the full display width `lw`, switching from character-wrap (where non-final rows nearly always fill `contentW`) to word-wrap (where earlier rows carry right-hand background padding) requires `rowMeta` to distinguish source text from background padding and record omitted wrap-break whitespace.

## Goals / Non-Goals

**Goals:**
- Wrap diff lines cleanly at whitespace boundaries while preserving inline `diffx.Span.Changed` highlights across tokens that span multiple diff spans.
- Keep mouse drag selection, keyboard `V` selection, and unwrapped clipboard copy exact across word-wrapped lines, oversized grapheme-wrapped tokens, and blank diff source lines.
- Make `‹` / `›` tab-bar clicks jump directly to the first hidden tab off that edge without adding stateful tab-strip scroll offsets.

**Non-Goals:**
- Punctuation-aware wrapping (`/` or `-`), hanging indentation on continuation rows, or changes to markdown (Glamour) wrapping.
- Scrolling the tab bar independently of the active tab.

## Decisions

### 1. Cross-span whitespace tokenization in `wrapSpansWithMethod`
- **Choice**: Flatten the incoming `[]diffx.Span` (after expanding `\t` to 4 spaces) into a stream of styled graphemes (`text`, `width`, `changed`, `space`), then group contiguous non-space graphemes into word tokens and contiguous space graphemes into whitespace tokens before laying out rows.
- **Row layout rules**:
  - Leading whitespace at `col == 0` on the first row (real source indentation) is emitted normally (or grapheme-wrapped if wider than `contentW`).
  - A whitespace run followed by a word token is buffered until the following word is measured:
    - If `col + spaceW + wordW <= contentW`: emit both the whitespace run and the word on the current row.
    - Otherwise, if `col > 0`: break the row before the word; omit the whitespace run from the rendered edge (so inline `Changed` highlights never dangle on trailing whitespace and continuation rows start flush-left), and attach that omitted whitespace string as `wrapSep` on the next row.
    - If `wordW > contentW`: after starting on a fresh row (when `col > 0`), emit the word grapheme-by-grapheme across as many rows as needed with `wrapSep: ""`.
  - Trailing whitespace at the end of a line is emitted if it fits (or wrapped/truncated cleanly) and trimmed by `extractSelection` as before.
- **Return type**: Change `wrapSpansWithMethod` to return `[]wrappedDiffRow` (`spans []diffx.Span`, `wrapSep string`) so `renderGitLabDiffWithMethod` can emit exact `rowMeta` for each display row.
- **Alternative considered**: Keeping break whitespace on Row `i` instead of storing `wrapSep` on Row `i+1`. Rejected because (a) when a word ends at exact column `contentW` the break space wouldn't fit on Row `i` anyway, and (b) when the break space has `Changed: true` it would render a stray highlighted cell past the last word on Row `i`.

### 2. Selection metadata (`rowMeta.end` and `rowMeta.wrapSep`)
- **Choice**: Extend `rowMeta` with:
  - `end int`: exclusive display column where actual source text ends on that row (`0` when unset, preserving existing behavior for markdown/plain views where `rows` is nil or zero-valued). For diff rows, `end = used` before right-hand background padding is appended (so `end == start` on an empty diff source line).
  - `wrapSep string`: omitted break whitespace between row `i-1` and continuation row `i` (`""` for hard grapheme wraps).
- **Extraction (`extractSelectionWithMethod`)**:
  - Keep the existing gutter check (`if rm.start > 0 && c1 <= c0 { continue }`) **before** clamping to `rm.end` so multi-line drags spanning an empty diff source line (`rm.end == rm.start`) still append `""` and preserve the blank line.
  - Clamp the slice end to `endCol := c1; if rm.end > 0 { endCol = min(endCol, rm.end) }`, slicing `cutWidth(plain, c0, endCol, wm)` when `endCol > c0`.
  - When joining continuation row `i` (`rm.cont && prev == i-1 && len(parts) > 0`), prepend `rm.wrapSep` only when the previous row reached its real text end (`prevReachedEnd`) and the current row starts at `rm.start` (`c0 <= rm.start`).
- **Highlighting (`applySelectionWithMethod`)**:
  - Keep highlighting bounded by `rm.end` when `rm.end > 0` so dragging purely inside right-hand background padding past the end of a short diff line does not flash a highlight (matching release behavior where empty text clears selection).
- **Keyboard selection (`selectableColumns`)**:
  - Already strips trailing spaces via `strings.TrimRight`, so cursor columns naturally stop at real text; when `keyboardRange` spans rows, `lineRange` sets `c1 = lw >= rm.end` on the earlier row and `c0 = 0 <= rm.start` on the continuation row, seamlessly triggering `rm.wrapSep` reconstruction.

### 3. Direct hidden-tab jumps on `‹` / `›` overflow arrows
- **Choice**: In `tabBarLayout`, set the `‹` hit-box (`lo > 0`) to `tabKey: tabs[lo-1].key` and the `›` hit-box (`hi < len(parts)`) to `tabKey: tabs[hi].key`, removing the unused `delta` field from `headerHit` and the `case h.delta != 0` branch in `clickMainHeader`.
- **Why**: `tabWindowRange` already recomputes the visible window `[lo, hi)` around the newly active tab, so activating `tabs[hi]` or `tabs[lo-1]` immediately slides the window to reveal the hidden tab and its neighbors with zero extra state.
- **Alternative considered**: Tracking a separate tab scroll offset per target. Rejected because it adds per-target UI state, can leave the active tab scrolled off-screen, and requires two clicks to open a hidden tab.

## Risks / Trade-offs

- **Blank diff line preservation** → Clamping `c1` to `rm.end` before the gutter check would drop blank source lines in multi-line diff copies; mitigated by keeping the gutter check against raw `c1` first and explicitly testing `TestExtractSelectionDiffKeepsBlankSourceLines` alongside word-wrapped lines.
- **Partial selections across a wrap boundary** → If a user starts a drag partway into Row `i+1` or ends before the last word of Row `i`, prepending `wrapSep` unconditionally would insert a stray space; mitigated by only inserting `wrapSep` when Row `i` reached `rm.end` and Row `i+1` started at `rm.start`.
- **Single-tab narrower than `maxW`** → When a single active tab exceeds `maxW`, `col >= maxW` already suppresses the `›` hit-box, so `tabs[hi]` is never out of bounds (`hi < len(parts)` is guarded).
