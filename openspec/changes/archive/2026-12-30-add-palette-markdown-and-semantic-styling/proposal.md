# Proposal

## Why

In `internal/ui/theme.go`, five of the seven dark themes (`default`, `matte-industrial`, `catppuccin-mocha`, `gruvbox`, `nord`) fall back to stock Glamour `"dark"` and all seven light themes fall back to stock `"light"`. Several theme tokens also suffer from weak contrast (such as `default` light `dim` at 3.48:1 and muted dark borders/errors), TUI chrome lacks italic/bold typographic contrast between structural headers and secondary prose, and rendered OpenSpec artifacts (`tasks.md`, main specs, and delta specs) lack semantic visual cues for completed tasks, delta section operations, and normative requirement keywords.

## What Changes

- Revamp all built-in theme palettes (`default`, `matte-industrial`, `catppuccin-mocha`, `tokyo-night`, `gruvbox`, `nord`, `dracula`) and add an 8th futuristic OLED dark theme (`cyber-oled`: OLED noir surfaces, electric cyan, neon magenta, cyber mint, and ultraviolet) in both dark and light modes for WCAG-safe foreground contrast, crisp selection/diff surface separation, and preserved `<15s` vs `<2m` freshness dot contrast.
- Introduce a consistent bold/italic/underline typographic hierarchy across TUI chrome (italic proposal summaries, spec purposes, empty-state/clean-diff placeholders, and diff `@@` hunk headers; bold active headers, panel titles, and high-severity error/conflict indicators).
- Derive a complete Glamour `ansi.StyleConfig` (including bold/italic headings, italic blockquotes and code comments, bold keywords/functions/errors, links, and inline code) directly from each theme's resolved `themePalette` across all eight built-in themes in both light and dark modes (replacing stock Glamour presets).
- Add OpenSpec-aware semantic highlighting in rendered Markdown documents:
  - **`tasks.md`**: render checked checkboxes (`- [x]` / `- [X]`) with a bold green `✓` marker and dimmed task prose across wrapped lines so remaining unchecked `[ ]` tasks stand out immediately.
  - **Main specs and delta specs**: tint `## ADDED / MODIFIED / REMOVED / RENAMED Requirements` headings in bold semantic palette colors (`added`, `modified`, `removed`, `renamed`) and highlight normative keywords (`SHALL`, `MUST`, `SHALL NOT`, `MUST NOT`) and scenario keywords (`WHEN`, `THEN`, `AND`) outside fenced code blocks and inline code spans.
- Keep `Ctrl+F` search alignment, OSC-8 link hit-testing (`Ctrl+Click`), table of contents line mapping (`outlineRows`), and plain-text copy/selection intact across all themes and document types.

## Capabilities

### New Capabilities
- *(none)*

### Modified Capabilities
- `tui-navigation-and-layout`: Expand built-in themes to eight by adding `cyber-oled` (`1`–`8` quick-jump in Theme Picker), and require contrast-verified dark and light palettes and clear bold/italic/underline typographic hierarchy across all eight built-in themes and TUI chrome.
- `tui-document-viewing`: Require palette-derived Markdown rendering and typography for all eight built-in themes in light and dark modes, plus OpenSpec semantic highlighting for `tasks.md` checkboxes and spec/delta headings and normative keywords without altering source files, copied text, links, outlines, or search alignment.

## Impact

- **Affected packages**: `internal/ui` (`theme.go`, `theme_style.go`, new `markdown_style.go`, `mainpane.go`, `mainpane_content.go`, `mainpane_header.go`, `render_list.go`, `diffrender.go`, `outline.go`, `outline_render.go`, `search.go`, plus unit tests in `theme_test.go`, `markdown_render_test.go`, `search_test.go`, `outline_test.go`) and documentation (`README.md`, `docs/fork-changes.md`).
- **Keyboard shortcuts & CLI flags**: None added or changed (`--theme`, `LAZYOPENSPEC_THEME`, and `t` Theme Picker continue to work unchanged and live-preview the revamped palettes and Markdown styles immediately).
- **Cross-platform (macOS, Linux, Windows)**: Pure in-process hex/SGR styling via Glamour/Lip Gloss with zero external dependencies or platform-specific syscalls; uses standard ANSI bold/italic/underline and Unicode `✓` while respecting terminal light/dark polarity and `NO_COLOR`/ANSI stripping in tests.
- **Out of scope**: Custom external theme/CSS configuration files, interactive checkbox toggling or mutating `tasks.md` on disk (preserving the strictly read-only viewer model), and changing YAML token semantics.
