## MODIFIED Requirements

### Requirement: Search controls and feedback
Search and filter inputs SHALL accept ordinary text without triggering navigation shortcuts. Escape or clicking outside the Search modal SHALL close Search without navigating; Escape during filter editing SHALL cancel it. Inside Search, `up`/`down`, `pgup`/`pgdown`, and the mouse wheel SHALL move or scroll results, and `enter` or left-clicking a result row SHALL open it. The viewer SHALL show styled responsive modal hints, search progress, and remain usable in compact layouts.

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

## ADDED Requirements

### Requirement: Search modal visual parity and excerpt match highlighting
The Search modal SHALL style its title, `i of N` counter, prompt, italic empty/loading states, and rows using the active color theme rather than a hardcoded full-row yellow banner. Selected rows SHALL use the theme selection background with a left accent cursor (`▌`), while matched query substrings inside every result's excerpt (selected and unselected) SHALL receive distinct high-contrast highlighting with underline fallback for monochrome profiles.

#### Scenario: Selected row uses active theme styling and highlights only the matched span
- **WHEN** Search displays multiple matching results in any built-in theme (including dark, light, or OLED black mode)
- **THEN** the selected row renders with the active theme's selection background and a `▌` cursor bar instead of painting the entire row solid yellow
- **AND** only the matched query text inside each result's excerpt is highlighted on both selected and unselected rows

#### Scenario: Matched span remains visible when excerpt is truncated
- **WHEN** a search match occurs after a long leading prefix in a narrow Search modal
- **THEN** the excerpt trims leading context as needed so the highlighted matched substring stays visible within the row width

#### Scenario: Monochrome and NO_COLOR fallback keeps selection and matches legible
- **WHEN** Search renders under an ASCII/no-color profile
- **THEN** the selected row remains identifiable by the `▌` cursor and matched substrings remain underlined
