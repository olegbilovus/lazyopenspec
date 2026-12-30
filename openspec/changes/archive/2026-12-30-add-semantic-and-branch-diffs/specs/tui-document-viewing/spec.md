# Spec Delta

## ADDED Requirements

### Requirement: Diff base cycling outside Activity
Outside Activity, pressing `d` SHALL continue to default to `vs HEAD`, while pressing `D` (or clicking the tab-bar `[diff: ...]` badge when multiple bases apply) SHALL cycle eligible diff bases: `vs HEAD`, semantic `vs main spec` on active delta tabs when a main spec exists, and `vs base branch` in Git repositories. Pressing `D` when diff mode is off SHALL enable diff mode on the first alternate base.

#### Scenario: Pressing d keeps vs HEAD default on delta and regular tabs
- **WHEN** diff mode has not been switched to another base and the user presses `d` on a file or delta tab in Changes, Specs, or Archive
- **THEN** the main pane enters diff mode against `HEAD` and displays `[diff vs HEAD]` in the tab bar

#### Scenario: Pressing D when diff mode is off enables the first alternate base
- **WHEN** diff mode is off and the user presses `D` on an active delta tab whose target main spec exists
- **THEN** diff mode turns on in semantic diff mode (`vs specs/<cap>/spec.md`)
- **AND** on a non-delta file tab in a Git repository, pressing `D` turns diff mode on in branch-baseline diff mode (`vs <base>`)

#### Scenario: Cycling diff bases with D and clicking the tab-bar badge
- **WHEN** diff mode is active on an active delta tab in a Git repository with an existing main spec
- **THEN** pressing `D` or left-clicking the tab-bar `[diff: ...]` badge cycles `vs HEAD` → `vs specs/<cap>/spec.md` → `vs <base>` → `vs HEAD`

#### Scenario: Switching from a delta tab to a non-delta tab falls back gracefully
- **WHEN** semantic diff mode (`vs main spec`) is active on a delta tab and the user switches to `proposal.md` or an archived artifact
- **THEN** the viewer falls back to `vs HEAD` for that ineligible tab without error
- **AND** switching back to an eligible active delta tab restores semantic diff mode

#### Scenario: Pressing D on virtual tabs or when no alternate base applies
- **WHEN** the active tab is `Problems`, `History`, a conflict deletion tab, or a non-delta file outside a Git repository
- **THEN** pressing `D` leaves the current view and diff mode unchanged
- **AND** the tab bar does not expose a clickable diff-base badge for that tab

### Requirement: Semantic delta projection diff outside Activity
When viewing an active delta spec tab (in Changes or as a pending `Δ` tab on Specs) whose target main spec exists, semantic diff mode SHALL project the delta's `RENAMED`, `REMOVED`, `MODIFIED`, and `ADDED` operations onto the main spec in memory and render the GitLab MR-style diff without marking untouched requirements as deleted. This mode SHALL work even outside Git and refresh live when either file changes.

#### Scenario: Semantic diff of an active change delta tab against its main spec
- **WHEN** an active change's `Δ auth` tab modifies one requirement of `openspec/specs/auth/spec.md` (which has other untouched requirements) and the user views it in semantic diff mode
- **THEN** the main pane renders the GitLab MR-style diff between `openspec/specs/auth/spec.md` and the projected spec
- **AND** untouched requirements in `openspec/specs/auth/spec.md` are not shown as deleted

#### Scenario: Semantic diff of a pending delta tab opened from Specs
- **WHEN** a user selects `auth` in Specs, switches to a pending `Δ <change-id>` tab, and activates semantic diff mode with `D`
- **THEN** the main pane projects that pending delta onto `openspec/specs/auth/spec.md` and renders the GitLab MR-style diff

#### Scenario: Semantic diff works outside a Git repository
- **WHEN** the watched directory is not inside a Git repository and an active delta tab has an existing main spec
- **THEN** pressing `D` displays the semantic projection diff against `openspec/specs/<cap>/spec.md` without requiring Git

#### Scenario: Delta with no recognizable operations displays an informative message
- **WHEN** an active delta file contains no recognizable `ADDED`, `MODIFIED`, `REMOVED`, or `RENAMED` sections and semantic diff mode is active
- **THEN** the main pane displays a muted message stating there are no recognizable delta operations to project

#### Scenario: Live edits to the delta or main spec refresh the semantic diff
- **WHEN** semantic diff mode is active and an agent saves an edit to either the delta spec or its target main spec
- **THEN** the main pane refreshes the projected diff on the next reload while preserving scroll position

### Requirement: Diff base scroll memory and discoverability
The viewer SHALL preserve scroll position independently per file tab and effective diff base, and SHALL shorten long semantic diff badges on narrow terminals so file tabs remain readable. Help (`?`) and applicable footer hints SHALL describe `D` for cycling diff bases outside Activity alongside Activity's step/total toggle.

#### Scenario: Independent scroll memory across diff bases
- **WHEN** a user scrolls midway down a file's `vs HEAD` diff, switches to `vs base branch` with `D` and scrolls elsewhere, and cycles back to `vs HEAD`
- **THEN** each diff base restores its own scroll offset independently of the other diff bases and of rendered Markdown mode

#### Scenario: Help and footer hints advertise D outside Activity
- **WHEN** the user opens `?` Help or views an eligible file tab with diff mode active outside Activity
- **THEN** Help explains `D` for cycling diff bases outside Activity and toggling Step/Total in Activity
- **AND** the footer shows a `D` hint naming the next diff base when space permits

#### Scenario: Narrow tab bar shortens long semantic diff badges
- **WHEN** semantic diff mode is active on a capability with a long name in a narrow main pane where `[diff: vs specs/<cap>/spec.md]` would exceed half the tab-bar width
- **THEN** the tab bar displays the shortened clickable badge `[diff: vs main spec]` so artifact tabs remain visible
