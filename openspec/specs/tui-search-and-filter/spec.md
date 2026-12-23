# tui-search-and-filter Specification

## Purpose

Help users find visible OpenSpec content and narrow navigation lists while monitoring a repository.

## Requirements

### Requirement: Filter navigation lists
Pressing `/` in Changes, Specs, Archive, or Activity SHALL open an editable filter for that list. Matching SHALL be case-insensitive and literal against row names and displayed metadata, including source labels. The list SHALL update while typing and show the active query and matching count. Enter SHALL keep the filter and return to list navigation. Escape during editing SHALL restore the prior filter.

#### Scenario: Filter changes by name
- **WHEN** a user types `auth` into the Changes filter
- **THEN** only matching Changes rows remain visible and the preview follows the selected result

#### Scenario: No matching rows
- **WHEN** the current list filter matches no rows
- **THEN** the panel shows a no-matches state and remains usable for editing or clearing the filter

### Requirement: Filter state and navigation
Each list SHALL keep its own filter within each session until cleared. Pressing `/` and deleting the query SHALL clear it. When a filter changes or a snapshot reloads, the viewer SHALL retain the selected item when still visible, otherwise select the nearest available row. Clearing the filter SHALL restore the item selected before filtering if it still exists.

#### Scenario: Return to a filtered panel
- **WHEN** a user filters Specs, switches to Changes, and then returns to Specs
- **THEN** the Specs filter and its visible results remain active

#### Scenario: Live update changes filter membership
- **WHEN** an item is renamed or updated so it no longer matches an active filter
- **THEN** it leaves the filtered list on refresh and selection moves to an available result

### Requirement: Search visible repository content
Pressing `ctrl+f` SHALL open a repository search interface. It SHALL search case-insensitive literal text displayed when rendering active change artifacts, main specs, project config, and archived artifacts in the current repository view, including linked worktrees. It SHALL exclude source syntax and link destinations that are not displayed. Results SHALL identify the item, artifact, source worktree when relevant, and matching visible text.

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

### Requirement: Open and highlight search matches
Selecting a search result SHALL open the matching artifact in the main pane, scroll to the match, and visibly highlight the matching rendered text. The highlight SHALL remain aligned across wrapping, terminal resizing, and theme changes. The user SHALL be able to return to the result list and select another match. Search highlighting SHALL not change copied document text or activate links.

#### Scenario: Match spans wrapped rows
- **WHEN** a user selects a match whose visible text wraps across document rows
- **THEN** the viewer scrolls to the match and highlights the matching text across those rows

#### Scenario: Search result in an archived artifact
- **WHEN** a user selects a matching archived artifact
- **THEN** the viewer opens its Archive item and exact artifact tab with the match highlighted

### Requirement: Search state during live updates
Search results SHALL reflect successful snapshot updates for the active repository. The selected result SHALL remain selected when its match still exists. If it disappears, the viewer SHALL select an available result or show no results. Follow mode SHALL NOT interrupt an open search or replace a search-selected document while its highlight is active. Search state SHALL be independent per session.

#### Scenario: Edit introduces a match
- **WHEN** an agent saves an artifact containing the active query
- **THEN** the matching result appears after the next successful refresh

#### Scenario: Follow mode while searching
- **WHEN** follow mode is enabled and an event arrives during an open search
- **THEN** the search stays open and results refresh without navigating away

#### Scenario: Switch sessions
- **WHEN** a user switches to another session and searches
- **THEN** results come from that session's repository view and the first session's search state is retained

### Requirement: Search controls and feedback
Search and filter inputs SHALL accept ordinary text without triggering navigation shortcuts. Escape SHALL close the search interface or cancel filter editing. The viewer SHALL expose the controls in Help and contextual hints, show search progress while results are being computed, and remain usable in compact layouts.

#### Scenario: Search in a short terminal
- **WHEN** a user opens search in a 60-by-16 terminal
- **THEN** the query, results or empty state, and controls remain accessible
