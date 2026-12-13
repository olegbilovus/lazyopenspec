# Design

## Context

See [proposal.md](proposal.md) for motivation and scope.

Currently, `internal/ui/model.go` enables `tea.MouseModeCellMotion` in `View()` and handles `tea.MouseClickMsg` and `tea.MouseWheelMsg`, while ignoring `tea.MouseMotionMsg` and `tea.MouseReleaseMsg`. The main pane (`internal/ui/mainpane.go`) renders markdown via `glamour` or unified diffs via `colorDiff` into a `bubbles/v2/viewport`, sitting inside a 1-cell border below 5 header/tab/rule rows (`mainChromeRows = 5`). Every redraw checks a composite `contentKey` in `syncMain()` before re-populating the viewport.

## Goals / Non-Goals

**Goals:**
- Map terminal mouse coordinates accurately into logical document coordinates `(line, col)` inside the main pane viewport across landscape, portrait, and zoomed layouts.
- Render selection highlights cleanly over ANSI-styled markdown and diff output without breaking line width invariants (`TestViewFitsTerminal`) or corrupting escape sequences.
- Extract clean plain text across single-line and multi-line selections (including wide/Unicode graphemes) and copy reliably on macOS, Linux, and Windows without adding external Go dependencies.
- Automatically invalidate selection whenever the rendered document changes (including live agent edits).

**Non-Goals:**
- Supporting selection inside list panels or header/tab chrome.
- Refactoring `glamour` rendering or replacing `bubbles/v2/viewport`.
- Adding persistent clipboard history or system clipboard polling.

## Decisions

### 1. Store selection in document-space coordinates `(line, col)`
Store a small `selection` value on `Model` containing `active` (mouse currently dragging), `hasRange` (anchor and head differ), `anchor` (`docPos{line, col}`), and `head` (`docPos{line, col}`), where `line` is the 0-based index into the viewport's rendered content lines (`vp.YOffset() + (mouse.Y - vpRect.y)`) and `col` is the 0-based terminal display column (`mouse.X - vpRect.x`).

- **Why:** Storing document-space coordinates (rather than screen-space coordinates) means scrolling the viewport while dragging or after selecting keeps the highlight anchored to the exact text lines.
- **Alternative considered:** Screen-space coordinates — breaks as soon as the user scrolls while dragging or after selecting.

### 2. Compute an explicit viewport content rect in `geometry`
Add a helper (e.g. `mainViewportRect()`) derived from `g.main`:
- `x = g.main.x + 1` (left border)
- `y = g.main.y + 1 + mainChromeRows` (top border + 3 header rows + tab bar + horizontal rule)
- `w = max(g.main.w - 2, 0)`
- `h = max(g.main.h - 2 - mainChromeRows, 0)`

`MouseClickMsg` inside `vpRect` focuses `panelMain`, clears any prior selection, and starts a drag (`anchor = head = pos`). `MouseClickMsg` inside `g.main` chrome (header/tabs) focuses `panelMain` and clears any active selection without starting a drag. Clicking a side panel also clears any active selection.

### 3. ANSI-aware highlighting and plain-text extraction via `x/ansi`
Keep the unhighlighted rendered content lines (split on `\n`) alongside the viewport content.
- **Plain-text extraction:** For each line in the normalized range `[start..end]`, strip ANSI (`ansi.Strip(line)`), slice by display-column width using `ansi.Cut(plain, colStart, colEnd)` (which respects grapheme clusters and wide runes), trim trailing whitespace on each selected line, and join with `\n`.
- **Visual highlighting:** Apply selection highlighting only to the visible viewport output (or re-apply to the rendered lines via a lightweight `applySelection` pass over the affected line range before passing to `vp.SetContent`, restoring the cached base content when cleared). Splitting each highlighted line into `prefix = ansi.Cut(line, 0, c0)`, `mid = ansi.Strip(ansi.Cut(line, c0, c1))`, `suffix = ansi.Cut(line, c1, maxWidth)` and wrapping `mid` in a dedicated selection theme style (e.g., `theme.docSel`, contrasting background + foreground for both light and dark themes) guarantees valid ANSI resets and exact display widths.
- **Alternative considered:** Using `viewport.SetHighlights` — `viewport.SetHighlights` expects byte-index ranges matched against the raw string and does not handle arbitrary column-based drag ranges across ANSI-styled lines cleanly.

### 4. Auto-scroll on drag past edge and wheel-while-dragging
- On `MouseMotionMsg` while dragging: if `mouse.Y < vpRect.y`, call `vp.ScrollUp(1)` and clamp `row = 0`; if `mouse.Y >= vpRect.y + vpRect.h`, call `vp.ScrollDown(1)` and clamp `row = vpRect.h - 1`. Clamp `col` to `[0, vpRect.w]`.
- On `MouseWheelMsg` while dragging inside `panelMain`: scroll the viewport as usual and update `head` to the new document position under the pointer so multi-page wheel-assisted drags work naturally.

### 5. Dual clipboard delivery (OSC 52 + native OS fallback)
Return a Bubble Tea command batch on copy:
1. `tea.SetClipboard(text)` (OSC 52 — works over SSH, tmux, Windows Terminal, iTerm2, Ghostty, WezTerm, Kitty, Alacritty).
2. A best-effort background `tea.Cmd` invoking the platform's native clipboard utility with a short timeout (e.g., 1s):
   - `windows`: `clip` (writing UTF-16LE or standard input via `cmd`/`clip`; note `clip.exe` reads the active console code page unless UTF-16LE with BOM or PowerShell `Set-Clipboard` is used — test/use `clip.exe` with UTF-16LE or `Set-Clipboard` carefully so Unicode arrows like `→` and `Δ` don't get mangled on Windows).
   - `darwin`: `pbcopy`.
   - `linux` / other unix: try `wl-copy` (when `WAYLAND_DISPLAY` is set), then `xclip -selection clipboard`, then `xsel --clipboard --input`.
   - Errors from the native helper are silently ignored when OSC 52 was also emitted, so missing Linux clipboard binaries or headless SSH sessions never show spurious error banners.
- **Alternative considered:** Adding a third-party clipboard Go module (CGO/C dependencies on Linux X11) — rejected to keep builds pure Go and zero-CGO for GoReleaser cross-compilation.

### 6. Automatic selection cancellation via `syncMain()`
Whenever `syncMain()` detects a `contentKey` change (which already encodes target, tab, diff mode, file mtime, git dirty state, viewport width/height, theme dark/light, and `snap.Exists`), clear the active selection before setting the new content. This guarantees live agent file edits, tab switches, diff toggles, and terminal resizes all cancel the selection in one place without missing an edge case.

### 7. Footer copy confirmation feedback
Store a `copyNotice` string and `copyUntil time.Time` (e.g., `m.now.Add(2 * time.Second)`), plus a `tea.Tick(2*time.Second, ...)` message so the notice expires promptly even if `--interval` is large. While `m.now.Before(m.copyUntil)`, `renderFooter()` displays the notice (e.g., `Copied 3 lines` or `Copied 24 chars`) on the right or leading side of the footer (or in place of hints if narrow), while keeping `m.err` higher priority.

## Risks / Trade-offs

- **Windows Unicode in `clip.exe`** → `clip.exe` interprets stdin according to the legacy OEM code page unless given UTF-16LE (with BOM) or unless OSC 52 handles it. Mitigation: write UTF-16LE with BOM to `clip.exe` on Windows (or verify with unit tests) while also emitting `tea.SetClipboard` (OSC 52, which is UTF-8 native).
- **Double-copy in terminals that support both OSC 52 and local clipboard** → Both write the identical plain text, so the operation is idempotent; no observable glitch.
- **Trailing glamour margin spaces** → Glamour pads some lines with spaces to fill word-wrap width. Mitigation: trim trailing spaces per selected line (`strings.TrimRight(s, " ")`) while preserving leading indentation on code blocks/lists.
- **Rapid agent edits while user is mid-drag** → Canceling selection on `syncMain()` content change matches the user's explicit requirement and avoids highlighting shifted/stale offsets.
