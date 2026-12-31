## MODIFIED Requirements

### Requirement: Filter state and navigation
Each list SHALL keep its own filter within each session until cleared. Pressing `Esc` on a focused list with an active filter (when not editing, clearing an error, or in another mode) SHALL clear it, and the panel title filter badge `/query (N) ×` SHALL allow clicking `×` to clear or clicking `/query (N)` to edit. Contextual footer hints SHALL advertise `esc clear` when applicable. Clearing a filter SHALL restore the pre-filter item if it still exists.

#### Scenario: Return to a filtered panel
- **WHEN** a user filters Specs, switches to Changes, and then returns to Specs
- **THEN** the Specs filter and its visible results remain active

#### Scenario: Live update changes filter membership
- **WHEN** an item is renamed or updated so it no longer matches an active filter
- **THEN** it leaves the filtered list on refresh and selection moves to an available result

#### Scenario: Clearing an active list filter with Escape
- **WHEN** the Changes panel has a committed `/` filter and focus, with no active error or overlay, and the user presses `Esc`
- **THEN** the Changes filter clears, all Changes rows reappear, and the pre-filter item is restored if it still exists
- **AND** while the filter is active on the focused list, the contextual footer includes `esc clear` when space permits

#### Scenario: Clicking the panel title filter badge edits or clears the filter
- **WHEN** a list panel displays an active `/query (N) ×` filter badge in its title (or compact portrait filter bar)
- **THEN** left-clicking `×` clears that panel's filter immediately
- **AND** left-clicking `/query (N)` focuses that panel and re-opens filter editing with the existing query
