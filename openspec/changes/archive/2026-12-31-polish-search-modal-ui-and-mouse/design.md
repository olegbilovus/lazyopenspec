# Design

## Context

See `proposal.md` for motivation and scope.

Currently, `internal/ui/search.go` renders the Search modal with:
- A hardcoded `#000000` on `#FFD700` bold+underlined banner (`searchHighlightStyle()`) across the entire selected row, while unselected rows are plain unstyled text with no inline match highlight.
- A raw unstyled footer string (`" ↑/↓ move  enter open  esc close"`) instead of `fitModalHints`.
- Stateless offset derivation (`offset := clamp(s.cursor-listH+1, ...)`) inside `renderSearch` rather than tracked scroll state, and early returns (`if m.search.open { return }`) in `internal/ui/model_mouse.go` that disable wheel, row-click, and click-outside dismissal.

Meanwhile, `theme_picker.go`, `session.go`, and `link_picker.go` share a consistent modal architecture (`painter`, `th.selBg`, `▌` accent bar, `th.title` / `th.muted` box chrome, `fitModalHints`, tracked `offset` + `clamp*Cursor()`, and click-outside/row-click/wheel handlers).

## Goals / Non-Goals

**Goals:**
- Unify `renderSearch` with the `painter` modal row style across all 8 built-in themes (dark, light, and OLED `#000000`) while keeping `searchHighlightStyle()` for inline matched-text spans (both in Search excerpts and in main-pane document highlights).
- Track `search.offset` cleanly so keyboard (`up`/`down`/`pgup`/`pgdown`), mouse wheel, and left-click hit-testing share the exact same visible list window and row coordinates.
- Use `fitModalHints` for styled, responsive footer hints that never clip tokens mid-word at `60 × 16`.

**Non-Goals:**
- Changing the search query engine, ranking, or document-level highlight mapping (`searchRunCached`, `searchPositions`, `highlightedDoc`).
- Adding in-document `/` find or `n`/`N` stepping (separate roadmap item UX2).

## Decisions

### 1. Exact matched-substring span in `searchResult`
**Decision:** Add `matchStart, matchLen int` (rune offsets within `excerpt`) to `searchResult`, populated in `searchRunCached` as `matchStart = i - lo` and `matchLen = len(needle)`.
- Because `strings.ReplaceAll(string(text[lo:hi]), "\n", " ")` preserves rune count 1:1, `matchStart` and `matchLen` index exact runes of `excerpt` even for Unicode/accented queries (`Café`).
- For synthetic `searchResult` values constructed directly in unit tests where `matchLen == 0` and `m.search.input.Value() != ""`, fall back to a case-insensitive substring lookup against `excerpt`.

### 2. Theme-consistent `painter` rows + smart excerpt windowing
**Decision:** Render each result row with `pt := &painter{bg: sel, th: th, w: w, wm: m.widthMethod}`:
- Left gutter: `▌` in `th.accent` when `sel`, `" "` otherwise, plus `" "` gap.
- Label: `hit.document.item` (bold; `th.accent` + bold when selected) + muted `"/"` + artifact name (`th.text` or `th.muted`) + optional muted `" [" + source + "]"` + muted `": "`.
- Excerpt windowing: compute remaining cell budget `avail` after label. If the full excerpt exceeds `avail` and the matched span would fall off the right edge, trim leading runes before `matchStart` and prepend `"…"` so the highlighted match stays visible inside the row.
- Matched substring styling: render the matched span with `searchHighlightStyle()` (`#000000` on `#FFD700`, bold + underline) directly (NOT overridden by `pt`'s `th.selBg`, so the match highlight pops clearly on both selected and unselected rows and preserves the `NO_COLOR`/ASCII underline fallback!). Surrounding excerpt text uses `th.text` on selected rows and `th.muted` on unselected rows via `pt.put(...)`.

**Alternative considered:** Using `th.accent` foreground without a distinct background for excerpt matches. Rejected because on selected rows (`th.selBg`) an accent-only foreground blends into the selected label, whereas keeping the compact high-contrast highlight solely on the matched span gives instant visual scanability and matches the main pane's document highlight color.

### 3. Shared modal geometry & tracked scroll offset
**Decision:** Extract small helpers on `Model`:
- `searchListStartRow(r rect) int` (y coordinate inside screen space of the first result row: `r.y + 3` when a subtle divider fits between input and results, or `r.y + 2` in ultra-short terminals — specifically: top border `r.y`, input line `r.y+1`, subtle rule `r.y+2` when `h >= 5`, results starting at `r.y+3`, blank + styled footer hint at bottom). Using one shared `searchLayout(r)` struct guarantees `renderSearch`, `clampSearchCursor`, `handleSearchWheel`, and `handleSearchClick` never drift on row indices!
- Add `offset int` to `searchState` and `clampSearchCursor()` called from `WindowSizeMsg`, `searchResultsMsg`, `handleSearchKey`, and `handleSearchWheel`.
- Update `openSearch()` to close `showHelp`, `showThemes` (with revert), `showSessions`, and `showLinks` for complete overlay exclusivity, and add `closeSearch()` used by `Esc` and outside clicks.

### 4. Mouse routing in `model_mouse.go`
**Decision:**
- In `handleWheel`: replace `if m.search.open { return }` with `if m.search.open { m.handleSearchWheel(delta); return }` (so wheel moves/scrolls results without leaking to background panels).
- In `handleClick`: replace `if m.search.open { return nil }` with `if m.search.open { m.handleSearchClick(mouse); return nil }` (outside click calls `closeSearch()`; click on a visible result row calls `openSearchResult(s.results[idx])`; click inside input/chrome does nothing and keeps modal open).
- In `handleMotion`: also include `m.search.open` in the drag guard for safety.

## Risks / Trade-offs

- **Existing unit test `TestSearchSelectedResultStyle`** → Previously asserted that the entire selected row contained `48;2;255;215;0` (and failed if unselected rows did). We will update `TestSearchSelectedResultStyle` to verify the new contract: selected row uses theme `selBg` + `▌` cursor (not full-row yellow), matched substring inside both selected and unselected excerpts is highlighted with high-contrast color + underline fallback, and rows fit within narrow widths.
- **Short `60 × 16` terminal height** → `searchRect()` gives `h = min(g.body.h-2, 18)` (`12` rows at 16-row terminal height, `10` inner rows), leaving room for input (1) + subtle rule (1) + 6 visible result rows + blank (1) + responsive `fitModalHints` footer (1). At extreme tiny heights (`h < 5`), omit the subtle divider and blank spacer gracefully so input and footer still render cleanly.
