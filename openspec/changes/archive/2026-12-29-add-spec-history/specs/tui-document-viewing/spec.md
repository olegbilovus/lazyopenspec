## ADDED Requirements

### Requirement: Spec history tab and header chip
Main specs with archived deltas SHALL show a `History N` tab after `spec.md` and pending `Δ` tabs, before any conflict source or `Problems` tab, and a clickable `History N` chip in the full spec header. Clicking the chip SHALL open `History` in `Main`, and `H` from `Specs` or `Main` (outside Activity) SHALL toggle `History` (opening it in `Main`, or returning to `spec.md` when active); otherwise neither SHALL appear and `H` SHALL be a no-op.

#### Scenario: Main spec with archived deltas shows History tab and chip
- **WHEN** a main spec `user-auth` has two archived changes containing `specs/user-auth/spec.md` and no validation problems
- **THEN** the spec's tab bar includes `History 2` after `spec.md` and any pending `Δ` tabs
- **AND** the full spec detail header displays a clickable `History 2` chip
- **AND** clicking the chip or pressing `H` focuses the main pane and opens the `History 2` tab

#### Scenario: Pressing H again closes History back to spec.md
- **WHEN** the `History` tab is active for a main spec and the user presses `H` from `Main` or `Specs`
- **THEN** the active tab returns to `spec.md` and current panel focus is preserved

#### Scenario: History tab sits before Problems tab
- **WHEN** a main spec has both archived deltas and validation problems
- **THEN** its tab bar places `History N` before the trailing `Problems` tab

#### Scenario: Main spec with no archived deltas and project config
- **WHEN** a main spec has no archived changes targeting it, or when `config.yaml` is selected in `Specs`
- **THEN** no `History` tab or `History` header chip is shown
- **AND** pressing `H` leaves focus and the active tab unchanged

#### Scenario: Live update when a change is archived
- **WHEN** a user views a main spec and an active change targeting that spec is archived on disk
- **THEN** after the next reload the `History` tab and header chip appear (or increment `N`) with the newly archived change listed first

### Requirement: Spec history content and Archive navigation
The `History` tab SHALL list matching archived changes newest-first with archive date, change name, per-capability delta counts (`+`, `~`, `-`, `→`), and proposal summary, wrapping cleanly in narrow panes. `j`/`k`/arrows and `g`/`G`/`home`/`end` SHALL move the selection. `Enter` or left-clicking an entry SHALL select that change in `[3] Archive` (revealing it if filtered), open its `Δ <capability>` tab in Markdown view, and keep focus in `Main`.

#### Scenario: Browsing archived entries for a spec
- **WHEN** the user opens `History` on a spec touched by two archived changes on different dates
- **THEN** the entries appear newest-first with each change's archive date, name, per-capability delta counts, and proposal summary

#### Scenario: Jumping from History to an archived delta
- **WHEN** the user selects an archived change in `History` and presses `Enter` or left-clicks the entry
- **THEN** the Archive panel selects that archived change, the main pane stays focused on its `Δ <capability>` tab in Markdown view, and pressing `Esc` returns focus to the Archive panel

#### Scenario: Jumping while Archive is filtered
- **WHEN** the Archive panel has an active `/` filter that hides an archived change listed in a spec's `History` tab and the user activates that entry
- **THEN** the Archive panel reveals and selects that archived change and opens its `Δ <capability>` tab in the main pane

#### Scenario: Navigating History in a compact terminal
- **WHEN** a user selects a main spec with archived deltas in a 60-by-16 stacked layout and presses `H`
- **THEN** the `History` tab opens in the main pane and the user can move between entries with `j`/`k` and open one with `Enter`

#### Scenario: Narrow terminal wrapping keeps click targets accurate
- **WHEN** an archived change's name or proposal summary is wider than the main pane in the `History` tab
- **THEN** the entry wraps or truncates without breaking the layout, and clicking any wrapped line of that entry opens its archived delta

### Requirement: Spec history discoverability and view boundaries
Help and contextual footer hints SHALL document `H` to toggle History and `Enter` to open the selected archived change from `History`. The `History` tab SHALL derive its entries strictly from loaded files without running Git or the `openspec` CLI, SHALL NOT display a spec table of contents, diff view, or copyable text selection, SHALL NOT launch an external editor on `e`, and SHALL NOT create duplicate entries in repository content search.

#### Scenario: Discovering History controls
- **WHEN** a user selects a main spec with archived deltas in `Specs` or `Main`
- **THEN** the contextual footer includes `H history` when space permits
- **AND** when the `History` tab is active, the footer prioritizes `enter open archive`, `j/k select`, `[ ] tab`, and `H spec`
- **AND** `?` Help describes `H` and `enter (History)`

#### Scenario: View boundaries on the History tab
- **WHEN** the `History` tab is active and the user presses `V`, `o`, or `e`, or runs `ctrl+f` search
- **THEN** `V`, `o`, and `e` leave the `History` view unchanged without error
- **AND** `ctrl+f` searches actual archived artifacts rather than generated `History` tab rows

#### Scenario: Works without Git
- **WHEN** the repository is not a Git checkout and contains archived changes under `openspec/changes/archive/`
- **THEN** main specs still display their `History` tab and jump to `[3] Archive` normally
