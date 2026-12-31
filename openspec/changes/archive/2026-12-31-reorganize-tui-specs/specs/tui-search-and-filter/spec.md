# Spec Delta

## MODIFIED Requirements

### Requirement: Search visible repository content
Pressing `ctrl+f` SHALL open repository search over case-insensitive literal rendered text of active change artifacts, main specs, project config, and archived artifacts in the current repository view (including linked worktrees), excluding hidden syntax and link destinations. Results SHALL show item, artifact, worktree source when relevant, and excerpt with high-contrast matched-span highlighting (trimming leading context when narrow, with monochrome underline fallback).

#### Scenario: Find displayed link text
- **WHEN** a user searches for the visible label of a Markdown link
- **THEN** the corresponding artifact appears in the results
- **AND** a query occurring only in its hidden destination does not produce that match

#### Scenario: Find a linked worktree artifact
- **WHEN** a matching artifact belongs to a linked worktree in the current repository view
- **THEN** the result identifies that source and opens the artifact from that worktree

#### Scenario: No results
- **WHEN** a nonempty query has no matches
- **THEN** search shows a no-results state and lets the user edit the query or exit

#### Scenario: Matched span remains visible when excerpt is truncated
- **WHEN** a search match occurs after a long leading prefix in a narrow Search modal
- **THEN** the excerpt trims leading context as needed so the highlighted matched substring stays visible within the row width

### Requirement: Search controls and feedback
Search and filter inputs SHALL accept text without triggering shortcuts. `Esc` or clicking outside Search SHALL close it without navigating; `Esc` during filter editing SHALL cancel it. `up`/`down`, `pgup`/`pgdown`, and wheel SHALL move results; `enter`/click SHALL open them. The Search modal SHALL use the active theme for its title, `i of N` counter, prompt, italic empty/loading states, responsive hints, and selected rows (`▌` cursor + selection background, monochrome-legible).

#### Scenario: Search in a short terminal
- **WHEN** a user opens search in a 60-by-16 terminal
- **THEN** the query, results or empty state, and whole footer hints remain accessible without mid-token clipping

#### Scenario: Scrolling search results with the mouse wheel and paging keys
- **WHEN** Search displays more results than fit in the modal and the user scrolls the mouse wheel down or presses `pgdown`
- **THEN** the Search selection advances and the visible result window scrolls without scrolling the underlying panels or main pane

#### Scenario: Clicking a search result opens it
- **WHEN** Search displays matching results and the user left-clicks a visible result row
- **THEN** Search closes and opens that result's item, artifact tab, and highlighted match in the main pane

#### Scenario: Clicking outside the Search modal dismisses it
- **WHEN** Search is open over the live UI and the user left-clicks outside the modal bounds
- **THEN** Search closes without changing the active item, tab, or starting a text selection

#### Scenario: Selected row uses active theme styling and highlights only the matched span
- **WHEN** Search displays multiple matching results in any built-in theme (including dark, light, or OLED black mode)
- **THEN** the selected row renders with the active theme's selection background and a `▌` cursor bar instead of painting the entire row solid yellow
- **AND** only the matched query text inside each result's excerpt is highlighted on both selected and unselected rows

#### Scenario: Monochrome and NO_COLOR fallback keeps selection and matches legible
- **WHEN** Search renders under an ASCII/no-color profile
- **THEN** the selected row remains identifiable by the `▌` cursor and matched substrings remain underlined

## REMOVED Requirements

### Requirement: Search modal visual parity and excerpt match highlighting
**Reason**: Consolidated into `Search visible repository content` and `Search controls and feedback` in this specification.
**Migration**: See `Search visible repository content` and `Search controls and feedback` in `openspec/specs/tui-search-and-filter/spec.md`.
