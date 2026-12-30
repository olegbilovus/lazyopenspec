# Design

## Context

See [proposal.md](proposal.md) for motivation and scope. Currently, `internal/ui/theme.go` maps five dark themes (`default`, `matte-industrial`, `catppuccin-mocha`, `gruvbox`, `nord`) to Glamour's stock `"dark"` style and all seven light themes to stock `"light"`. Several palette tokens fall below 4.0:1 contrast on typical dark (`#16181D`) or light (`#FFFFFF`) terminal backgrounds (e.g., `default` light `dim` `#8A8A8A` is 3.48:1; `default` dark `dim` `#6C6C6C` is 3.55:1; `matte-industrial` dark `dim` `#7A8088` is 4.7:1 but `removed` `#C95D52` and `nord` dark `removed` `#BF616A` are muted on dark charcoal), and `internal/ui/theme_style.go` uses no italic styling anywhere in TUI chrome.

## Goals / Non-Goals

**Goals:**
- Revamp all 7 theme palettes in dark and light modes to achieve ≥ 4.5:1 contrast for primary `text` and ≥ 4.0:1 contrast for `dim`, `accent`, `added`, `modified`, `removed`, and `renamed` against reference dark (`#16181D`) and light (`#FFFFFF`) backgrounds while keeping each theme's signature aesthetic and dark freshness dot contrast ratio (`freshL > warmL*2.0 && freshL-warmL >= 0.20`).
- Establish a coherent bold/italic/underline typographic hierarchy across TUI chrome (`theme_style.go`, `mainpane_header.go`, `mainpane.go`, `mainpane_content.go`, `render_list.go`, `diffrender.go`) and Markdown (`markdown_style.go`).
- Derive a cohesive `glamouransi.StyleConfig` (including headings, blockquotes, rules, links, inline code, and Chroma syntax highlighting) from `themePalette` for all 7 built-in themes in both light and dark modes.
- Apply AST-accurate OpenSpec semantic styling to `tasks.md` and specs/deltas without altering code blocks, inline code, OSC-8 links, TOC row mapping, `Ctrl+F` search alignment, or plain-text copy.

**Non-Goals:**
- User-defined external theme/style files or mutating `tasks.md` on disk.
- Changing YAML token semantics or adding CLI flags/keybindings.

## Decisions

### 1. Contrast-verified palette revamp & TUI chrome typography (`theme.go`, `theme_style.go`)
Audit and refine all 7 themes in dark (against `#16181D`) and light (against `#FFFFFF`) modes while staying faithful to each palette's identity:
- **`default` (Adaptive Emerald & Mint)**: Crisp cool-slate `dim` (`#8B949E` dark / `#57606A` light), cleaner `faint` borders (`#444C56` dark / `#C4CCD4` light), vivid emerald `accent` (`#4ADEAC` dark / `#007054` light), high-contrast semantic statuses (`added`, `modified`, `removed`, `renamed`), and clean tinted diff/selection surfaces.
- **`matte-industrial` (Gunmetal, Amber & Sage)**: Richer warm amber `accent` (`#E6A845` dark / `#9A5200` light), crisper slate `dim` (`#8C939C` dark / `#5B616A` light), brighter oxidized sage `added` (`#8BB887` dark / `#326138` light) and rust `removed` (`#DF7065` dark / `#A63026` light), and refined steel `renamed` (`#88AEC4` dark / `#2F5870` light).
- **`catppuccin-mocha` (Mocha Dark / Latte Light)**: Authentic Catppuccin Mocha / Latte hues with contrast-verified `dim` (`#9399B2` Overlay2 dark / `#5C5F77` Subtext1 light) and higher-contrast Latte `modified` (`#B56B00` light so warnings meet ≥ 4.0:1 on white) and `added` (`#2E7D20` light).
- **`tokyo-night` (Deep Indigo, Cyan & Rose)**: Crisp Storm/Night dark tokens (`dim` `#8990B3`, `faint` `#414868`) and Tokyo Day light tokens with ≥ 4.0:1 `modified` (`#8C5A0B`) and `removed` (`#9E2F44`).
- **`gruvbox` (Retro Warm Orange, Olive & Aqua)**: Authentic Gruvbox Material-inspired dark/light contrast (`dim` `#A89984` dark / `#665C54` light, crisp `modified` `#B57614` / `#9E6300` light, `added` `#6B680A` light).
- **`nord` (Arctic Frost & Aurora)**: Elevated Nord frost/aurora contrast (`dim` `#8D9BB3` dark / `#566175` light, brightened Aurora red `removed` `#D8727C` dark / `#A33742` light, `modified` `#EBCB8B` dark / `#8F6516` light).
- **`dracula` (Vibrant Purple, Cyan & Green)**: Boosted Dracula comment `dim` (`#8696C7` dark / `#5A6282` light — keeping the iconic lavender-blue tint while passing ≥ 4.5:1 on `#16181D`), crisp light-mode `modified` (`#8E6700`).
- **`cyber-oled` (OLED Noir, Electric Cyan & Neon Magenta)**: New 8th futuristic dark/light theme tailored for pitch-black OLED screens — near-black obsidian surfaces (`selBg` `#0A1622`, `diffHeaderBg` `#0B0F17`, deep OLED glass diff tints), electric cyan `accent` (`#00F0FF`), neon cyber-mint `added` (`#00FF9C`), volt amber `modified` (`#FFD300`), laser magenta `removed` (`#FF3877`), and holo ultraviolet `renamed` (`#B97CFF`), paired with a crisp high-contrast light counterpart. Update `theme_picker.go` footer hint dynamically to `1-8 pick` (`fmt.Sprintf("1-%d", len(builtinThemes))`).

Add an automated contrast test (`TestThemePaletteContrast`) in `internal/ui/theme_test.go` verifying WCAG contrast ratios (`>= 4.5` for `text`, `>= 4.0` for `dim`, `accent`, `added`, `modified`, `removed`, `renamed`) across all 14 theme × polarity combinations alongside `TestDarkThemeFreshnessContrast`.

Enhance TUI chrome typography in `theme_style.go` and UI renderers:
- Add `mutedItalic` (`Foreground(t.dim).Italic(true)`) and apply it to proposal summaries, spec purposes (`mainpane_header.go`), empty-list messages (`render_list.go`), and clean-diff/placeholder messages (`mainpane.go`, `mainpane_content.go`).
- Add bold emphasis to high-severity badges (`remSt` errors/conflicts in headers and list rows, or dedicated `errBold` style) so `✗` errors and `⇄` conflicts stand out over muted metadata.
- Render `diffHunkBar` (`@@ -a,b +c,d @@`) with `Italic(true)` (keeping `diffHeaderBar` bold) so hunk headers separate visually from code lines.

### 2. Palette-derived `glamouransi.StyleConfig` for all 14 theme × polarity combinations
Add `internal/ui/markdown_style.go` with `colorHex(c color.Color) string` and `(t theme) markdownStyleConfig(kind markdownDocKind) glamouransi.StyleConfig`:
- Remove hardcoded `glamourDark`/`glamourLight` stock preset names from `themeSpec` in `internal/ui/theme.go`.
- Have `theme.glamourStyle()` return `fmt.Sprintf("%s:%t", t.name, t.isDark)` so renderer caches, search caches, and theme tests stay unique per theme and polarity.
- Map palette and typographic roles consistently across all 7 themes in light and dark modes:
  - `Document`: `Color: t.text`, `Margin: 2`, `BlockPrefix/Suffix: "\n"`.
  - `H1`: `t.accent` **Bold** on `t.selBg` (`Prefix: " "`, `Suffix: " "`).
  - `H2`: `t.accent` **Bold** (`## `); `H3`: `t.renamed` **Bold** (`### `); `H4`: `t.renamed` **Bold + Italic** (`#### ` — distinguishes `#### Scenario:` cleanly from `### Requirement:`); `H5`: `t.dim` **Bold**; `H6`: `t.dim` **Italic**.
  - `BlockQuote`: `t.dim` **Italic**, `Indent: 1`, `IndentToken: "│ "`; `HorizontalRule`: `t.faint`.
  - `Emph`: **Italic**; `Strong`: **Bold**; `Strikethrough`: **CrossedOut** + `t.dim`.
  - `Link` / `LinkText`: `t.accent` **Underline** / **Bold + Underline** (preserving `HyperlinkModeInline`).
  - `Code` (inline): `t.modified` on `t.diffHeaderBg` with `\u00a0` padding.
  - `CodeBlock`: `t.text` + palette-derived `glamouransi.Chroma` (`Comment` → `t.dim` **Italic**, `Operator`/`Punctuation` → `t.dim`, `Keyword*` → `t.accent` **Bold**, `KeywordType` → `t.renamed` **Bold**, `NameFunction`/`NameClass` → `t.renamed` **Bold**, `NameBuiltin`/`NameTag`/`NameAttribute`/`NameConstant` → `t.renamed`, `LiteralString*`/`GenericInserted` → `t.added`, `LiteralNumber`/`NameDecorator` → `t.modified`, `Error`/`GenericDeleted` → `t.removed` **Bold**, `Background` → `t.diffHeaderBg`).
  - `Task`: `Ticked: "✓ "` and `Unticked: "[ ] "` when `kind == mdDocTasks`; default `"[✓] "` / `"[ ] "` for generic Markdown.
  - `Table`: retain Glamour's box-drawing separators (`│`/`─`/`┼`) so `search.go`'s `tableLineMask` continues to normalize table rows identically.

### 3. Unified `markdownDocKind` and AST-driven OpenSpec semantic highlighting
Introduce `markdownDocKind` (`mdDocGeneric`, `mdDocTasks`, `mdDocSpec`, `mdDocDelta`) and pass `(th theme, kind markdownDocKind)` consistently across `mainpane.go` (regular & Activity), `outline.go`/`outline_render.go`, and `search.go`.

Use a Goldmark AST transformer (`semanticStyleTransformer{kind}`) paired with a single ANSI post-pass (`applySemanticMarkers`) inside `mdRenderer.render`:
- **`mdDocTasks`**: Wrap checked `extast.TaskCheckBox{IsChecked: true}` text blocks (excluding nested child `ast.List` blocks) with sibling zero-width sentinel links `los://task-done-start` .. `los://task-done-end`; post-pass colors leading `✓` in `th.added` **Bold** and dims all task prose across wrapped lines in `th.dim` while preserving real OSC-8 links.
- **`mdDocDelta`**: Wrap level-2 `ast.Heading` nodes matching `ADDED|MODIFIED|REMOVED|RENAMED Requirements` with `los://delta-<op>` .. `los://delta-end`; post-pass colors the entire heading line (including `## `) in bold semantic palette color (`th.added`/`th.modified`/`th.removed`/`th.renamed`).
- **`mdDocSpec` & `mdDocDelta`**: For `ast.Text` nodes outside `CodeBlock`, `FencedCodeBlock`, `CodeSpan`, `Heading`, `Link`, and `AutoLink`, wrap whole-word `SHALL NOT`, `MUST NOT`, `SHALL`, `MUST` (`los://kw-norm-*` → `th.accent` **Bold**) and bold/list-clause `WHEN`, `THEN`, `AND` (`los://kw-scen-*` → `th.renamed` **Bold**).
- Strip all `los://` OSC-8 sequences and their `\u200b` payload cleanly before returning from `mdRenderer.render`, leaving real OSC-8 links and `toc://` markers from `outline_render.go` completely untouched.

## Risks / Trade-offs

- **[Risk] Glamour inserts SGR resets inside a completed task** → Mitigation: `applySemanticMarkers` tracks active `task-done` state across SGR tokens and re-emits `th.dim` after resets and newlines until `task-done-end`.
- **[Risk] Raising `dim` contrast could erode hierarchy between primary `text` and muted labels** → Mitigation: Keep clear luminance separation between `text` (≥ 7:1–15:1) and `dim` (4.2:1–5.8:1) so muted metadata stays visibly quieter while comfortably legible.
- **[Risk] Renderer cache churn during Theme Picker live preview** → Mitigation: Increase `mdRenderer.renderers` cap from 4 to 32 so cycling all 7 themes remains instant.
