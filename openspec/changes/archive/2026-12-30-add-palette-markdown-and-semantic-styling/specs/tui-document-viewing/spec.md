# Spec Delta

## ADDED Requirements

### Requirement: Palette-derived Markdown styling
For every built-in color theme in both light and dark terminal modes, the viewer SHALL derive Markdown heading, link, blockquote, horizontal rule, inline code, and syntax-highlighted code block colors and typography (bold `H1`–`H3`, bold italic `H4`, italic blockquotes and code comments, bold code keywords/functions/errors, underlined links) from that theme's active palette rather than stock presets. Switching themes or polarity SHALL re-render Markdown immediately.

#### Scenario: Switching themes updates rendered Markdown colors
- **WHEN** the user switches from `default` to `matte-industrial` or `gruvbox` in dark mode while viewing a Markdown artifact
- **THEN** the rendered headings, links, inline code, and code blocks use colors derived from the active theme's palette rather than identical stock dark-preset ANSI colors

#### Scenario: Light and dark polarity produce distinct palette-derived Markdown styles
- **WHEN** the terminal background polarity changes between dark and light for any of the eight built-in themes
- **THEN** the viewer re-renders Markdown using that theme's light or dark palette colors

#### Scenario: Markdown typography distinguishes hierarchy and code elements
- **WHEN** a Markdown document containing `H1`–`H4` headings, blockquotes, links, emphasis, and a fenced code block with comments and keywords is rendered
- **THEN** `H1`–`H3` render bold, `H4` (`#### Scenario:`) renders bold italic, blockquotes and code comments render italic, keywords render bold, and links render underlined

#### Scenario: Theme Picker live preview updates Markdown styling
- **WHEN** the user opens the Theme Picker (`t`) and moves across themes while a Markdown artifact is open behind the modal
- **THEN** the visible Markdown preview updates live with each theme's palette-derived styling and reverts cleanly if canceled with `Esc`

### Requirement: OpenSpec semantic Markdown highlighting
When rendering `tasks.md`, checked task items SHALL display a bold green `✓` marker with dimmed task prose across wrapped lines while unchecked items stay full contrast. When rendering main or delta specs, `## ADDED / MODIFIED / REMOVED / RENAMED Requirements` headings SHALL use bold semantic palette colors and normative keywords (`SHALL`, `MUST`, `SHALL NOT`, `MUST NOT`, `WHEN`, `THEN`, `AND`) SHALL be emphasized outside code spans and code blocks.

#### Scenario: Completed tasks in tasks.md render with green checkmark and dimmed prose
- **WHEN** a user views a `tasks.md` artifact containing checked (`- [x]`) and unchecked (`- [ ]`) tasks, including a completed task whose text wraps across multiple lines
- **THEN** checked items display a bold green `✓` marker and dimmed prose on every wrapped line of that completed item
- **AND** unchecked items display `[ ]` at full contrast so remaining work stands out

#### Scenario: Delta operation headings use semantic palette colors
- **WHEN** a user views a delta spec containing `## ADDED Requirements`, `## MODIFIED Requirements`, `## REMOVED Requirements`, and `## RENAMED Requirements` headings
- **THEN** each operation heading renders bold in the theme's corresponding `added`, `modified`, `removed`, or `renamed` palette color

#### Scenario: Normative and scenario keywords are highlighted in specs and deltas
- **WHEN** a user views a main spec or delta spec containing `SHALL`, `MUST`, `SHALL NOT`, `MUST NOT`, `WHEN`, `THEN`, or `AND` in requirement or scenario text
- **THEN** those keywords are visibly emphasized in bold theme palette colors without changing the underlying words

#### Scenario: Code blocks and inline code are excluded from semantic highlighting
- **WHEN** a `tasks.md`, main spec, or delta spec contains `- [x]`, `## ADDED Requirements`, or `SHALL` inside a fenced code block or inline code span
- **THEN** those code samples retain standard code styling and are not altered by task or spec semantic highlighting

#### Scenario: Semantic styling preserves links, outlines, search alignment, and copy
- **WHEN** a user Ctrl+clicks a Markdown link, jumps from the table of contents, highlights a `Ctrl+F` search match, or selects and copies text in a semantically styled `tasks.md`, main spec, or delta spec
- **THEN** link activation, outline row jumps, search match highlights, and plain-text clipboard copies remain accurate and contain no hidden markers or escape sequences
