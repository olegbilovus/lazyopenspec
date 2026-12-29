# Design

## Context

See `proposal.md` for motivation. Today:
- `internal/spec/outline.go` (`ParseOutline`) parses requirements, scenarios, operation groups, and rename pairs for main and delta specs only.
- `internal/ui/outline_render.go` (`outlineRows`) maps 1-based source lines to rendered Glamour viewport rows using zero-width `OSC 8` `toc://<line>` markers inserted after heading hashes or list prefixes.
- `internal/ui/outline.go` (`withOutline`) prepends TOC lines directly to rendered content with `rowMeta{chrome: true}`, tracks collapse state in `tocCollapsed map[string]bool` (default `false`), and preserves reading anchor across reloads via `tocPreviousRows` / `tocPreviousAnchors`.
- `internal/ui/mainpane.go` enables `withOutline` only for main specs and deltas; `internal/ui/model_key.go` binds `o` to jump to `m.vp.GotoTop()` with `m.tocSelected = 0`, and `Esc` clears `m.tocFocused` without restoring scroll.

## Goals / Non-Goals

**Goals:**
- Separate the TOC cleanly from Markdown content with a full-width subtle divider rule (`─`), counted as non-copyable chrome in `m.tocRows`.
- Provide instant in-place collapse/expand via `O` without losing scroll position or changing panel focus, and make `o` context-aware (pre-selecting the active visible section and restoring scroll on `Esc`).
- Surface per-entry validation and conflict markers (`✗`, `!`, `⇄`) inside active main spec and delta spec TOCs using already-computed `Snapshot.Problems` and `m.conflictsByItem`.
- Extend outline parsing to non-spec Markdown artifacts (`proposal.md`, `design.md`, `tasks.md`, and other `.md` files with `##`/`###` headings), defaulting to collapsed and showing per-section `done/total` task counts on `tasks.md`.

**Non-Goals:**
- Changing `openspec` CLI-compatible parsers or validation counts (`ParseTasks`, `ParseSpec`, `ParseDelta`, `Validate`).
- Adding TOCs to `config.yaml`, `Problems`, `History`, diff views, or non-spec Markdown files with no `##`/`###` headings.
- Changing list-row conflict badges outside the TOC (tracked separately).

## Decisions

### 1. Extend `internal/spec/outline.go` with Markdown & Tasks outline parsing
- **Choice:** Keep `ParseOutline(src string, delta bool)` unchanged for specs/deltas and add `ParseMarkdownOutline(src string, withTasks bool) []OutlineEntry` alongside `TasksDone` / `TasksTotal` fields on `OutlineEntry`.
  - Uses `numberedLines` so fenced code blocks are ignored identically to spec parsing.
  - Extracts `## ` (`Kind: "section"`) and `### ` (`Kind: "subsection"`) headings in document order.
  - When `withTasks` is true (`tasks.md`), tracks top-level checkboxes via `taskRe` (`^[-*]\s+\[([\sxX])\]`) — matching `ParseTasks` parity — and attributes them to the active `## ` section (counting even inside fenced code if `ParseTasks` does, or scanning lines with fence tracking for headings while counting top-level checkboxes with `taskRe` so section totals match `ParseTasks`!).
- **Rationale:** Keeps spec/delta outline logic untouched while reusing `outlineRows`'s `OSC 8` line-to-row mapper seamlessly for `##` and `###` headings.

### 2. Visual separator rule & per-kind default collapse state
- **Choice:** Append one divider line (`strings.Repeat("─", max(width, 1))` styled with `th.subtle`) at the end of `lines` in `withOutline` (both expanded and collapsed) and mark it `rowMeta{chrome: true}` as part of `m.tocRows`.
  - Pass an `outlineOptions` struct into `withOutline` carrying `{mode, defaultCollapsed, badges}` so main/delta specs default to `collapsed = false` while non-spec Markdown artifacts default to `collapsed = true` when `identity` is absent from `m.tocCollapsed`.
  - Non-spec Markdown artifacts with 0 entries return `content, nil` immediately (`m.tocKey = ""`), omitting the TOC altogether.
- **Rationale:** Counting the divider rule inside `m.tocRows` automatically shifts `docLinks`, selection chrome skipping, search highlight row mapping, and reading anchor math with zero special cases.

### 3. Per-entry diagnostic & conflict markers (`✗`, `!`, `⇄`) in spec/delta outlines
- **Choice:** Build a lightweight per-render lookup (`tocBadges`) in `internal/ui/outline.go` from existing `m.problemsFor` (or target change's problems when viewing a pending delta `Δ <change>` on a main spec!) and `m.conflictsByItem[t.key()]` (only for active Changes and main Specs — never Archive or historical Activity snapshots):
  - **Problems:** Match `p.File` to the active file's relative path (`"spec.md"` for main spec, `a.Rel` for delta) and map `p.Line` to the outline entry whose `Line` or `DestinationLine` equals `p.Line` (or whose requirement/scenario line range owns `p.Line` when a problem sits on a body line beneath a requirement/scenario header). Record `hasError` (`✗`, `th.remSt`) and `hasWarning` (`!`, `th.modSt`).
  - **Conflicts:** For each `spec.Conflict` affecting the current item, match `source.File` (normalized with `normRootKey`) to the active tab's file path `tb.path`. Match `source.Line` to an entry's `Line` / `DestinationLine`, falling back to matching `e.Kind == "requirement" && strings.EqualFold(e.Name, c.Requirement)` when `source.Line == 0`. Record `hasConflict` (`⇄`, `th.remSt`).
  - Render markers appended right after the entry label (`  ✗`, `  !`, `  ⇄`), truncating the entry text first so badges stay visible within narrow widths.
- **Rationale:** Reuses already-computed validation and conflict reports with zero extra file reads or re-validation, and distinct `✗`/`!`/`⇄` symbols remain clear even without color.

### 4. `O` in-place collapse toggle & `o`/`Esc` active-section pre-selection + scroll restore
- **Choice:**
  - Add per-session fields `tocDefaultCollapsed bool`, `tocReturnY int`, `tocHasReturn bool` on `sessionState`.
  - **`O` key (`model_key.go`):** When `m.tocKey != ""` (from `panelMain` or any list preview panel, outside modals/filters/search/`keySel`), toggle `m.tocCollapsed[m.tocKey]` using the current effective collapsed state, leave `m.focus` unchanged, and trigger `m.mainKey = ""`. Existing `tocPreviousRows` / `tocPreviousAnchors` anchor math in `withOutline` keeps the user's current document row anchored in place. When `O` collapses the table while `m.tocFocused` is true, it also leaves TOC focus via `leaveOutline()` so the user returns directly to reading the document without getting stuck on the collapsed header (`Enter` on the header keeps TOC focus so `o` → `Enter` → `Enter` still toggles cleanly).
  - **`o` key (`model_key.go`):** When already focused on the TOC, pressing `o` again leaves TOC focus and restores the prior scroll offset (`leaveOutline()`). Otherwise, save `m.tocReturnY = m.vp.YOffset()` and `m.tocHasReturn = true`, focus `panelMain`, and set `m.tocFocused = true`.
    - If the TOC is expanded, has entries, and `m.vp.YOffset() >= m.tocRows`: find the last `tocItem` where `m.tocRows + item.target <= m.vp.YOffset()` (if any); select `m.tocSelected = i + 1` and scroll `m.vp` so that TOC row is visible (e.g. `m.vp.SetYOffset(max(row - m.vp.Height()/2, 0))` or `0` if within viewport).
    - Otherwise (at top of document or TOC is collapsed): select `m.tocSelected = 0` (table header, rendered with `"> "` spacing so `> ▸ Table of contents` stays distinct) and `m.vp.GotoTop()` so `o` → `Enter` collapses/expands as before.
  - **`j` / `down` past the end of the TOC (`outline.go`):** When `m.tocFocused` is true and `m.tocSelected >= len(m.tocEntries)` (including `0` when collapsed), pressing `j` or `down` leaves TOC focus (`tocFocused = false`, `tocHasReturn = false`) and scrolls the document down (`m.vp.ScrollDown(1)`) so downward navigation walks smoothly into the document body.
  - **`Esc` in `tocFocused`:** Set `m.tocFocused = false`, and if `m.tocHasReturn`, restore `m.vp.SetYOffset(m.tocReturnY)` and clear `m.tocHasReturn`. Activating an entry (`Enter`) clears `m.tocHasReturn` so the jump stays at the chosen heading!
- **Rationale:** Preserves backward compatibility with `o` → `Enter` at the top of a spec while completely eliminating scroll loss when inspecting the outline from partway down a long document.

## Risks / Trade-offs

- **Divider rule adds 1 row to `m.tocRows`:** Existing unit tests asserting `m.tocRows == 1` when collapsed will now observe `m.tocRows == 2` (header + divider). → Mitigation: Update those unit assertions in `internal/ui/outline_test.go` and verify `docLinks`, search highlight, selection chrome, and `60×16` compact navigation all respect `m.tocRows`.
- **Pending delta tab (`Δ <change>`) on a main spec needs that change's problems:** `m.problemsFor(t)` on `panelSpecs` returns the *main spec's* problems, not the pending change's delta problems. → Mitigation: Resolve delta problems by matching the pending change ID (`strings.TrimPrefix(tb.key, "Δ ")`) against `snapshot.ProblemsFor(spec.SubjectChange, changeID)` with `p.File == "specs/" + capID + "/spec.md"`.
- **Truncation of long headings with trailing task counts or badges:** Appending `2/5` or `✗ ⇄` after a long heading could get clipped at narrow widths. → Mitigation: Reserve badge/count cell width first, truncate the heading label with `"…"` to fit, then append the styled suffix so counts and markers stay readable.

## Migration Plan

No persistent data, configuration, or CLI flag changes. Reverting removes the enhancements cleanly.
