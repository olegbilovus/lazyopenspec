# tui-diff-viewing Specification

## Purpose
Defines GitLab MR-style diff rendering, working-tree diffs against HEAD and branch merge-base, diff base cycling, and semantic delta projection in the main pane.

## Requirements

### Requirement: GitLab MR-style diff rendering
Both git diffs and Activity version diffs SHALL render in GitLab MR style inside the main pane: a file header bar with path, `+added -removed` counts, and diff source badge; a dual old/new line-number gutter; full-width tinted green/red backgrounds; tinted hunk headers; and inline word-level highlights on paired lines. Long diff lines SHALL soft-wrap flush-left at whitespace boundaries, moving oversized tokens onto a fresh row before falling back to grapheme wrapping.

#### Scenario: Rendering modified lines with GitLab MR styling
- **WHEN** diff mode displays a hunk containing an adjacent deletion and addition line
- **THEN** the main pane renders old/new line numbers, tinted red/green line backgrounds, and stronger inline highlighting on the changed words
- **AND** every rendered line fits within the terminal width

#### Scenario: Wrapping long prose diff lines at word boundaries
- **WHEN** a diff line contains multiple words that exceed the available content width
- **THEN** the diff wraps at whitespace boundaries so whole words move intact onto flush-left continuation rows
- **AND** inline word-diff highlights on changed tokens remain intact without splitting mid-word or highlighting background padding

#### Scenario: Falling back to grapheme wrap for oversized tokens
- **WHEN** a diff line contains a single whitespace-free token wider than the available content width
- **THEN** if the current row already holds earlier text, the oversized token starts on a new continuation row before wrapping at grapheme boundaries
- **AND** every wrapped row fits within the terminal width

### Requirement: Working-tree diff view against HEAD
When viewing an item from Specs, Changes, or Archive, pressing `d` SHALL toggle diff mode (`[diff vs HEAD]`) in the main pane for the active file tab. The viewer SHALL display `git diff HEAD` output using GitLab MR-style diff rendering, diff untracked files (or repos with no commits) against `/dev/null`, and retain the previous diff while a refreshed diff loads.

#### Scenario: Diffing a modified tracked artifact
- **WHEN** the user presses `d` while viewing a modified tracked `proposal.md` from Changes or Specs
- **THEN** the main pane displays the GitLab MR-styled unified diff against `HEAD`

#### Scenario: Diffing an untracked artifact
- **WHEN** the user presses `d` while viewing an untracked `design.md` from Changes
- **THEN** the main pane displays the full file contents as an added diff against `/dev/null`

#### Scenario: Diffing a clean file
- **WHEN** the user presses `d` while viewing a file with no uncommitted changes from Specs or Changes
- **THEN** the main pane displays a message indicating there are no uncommitted changes for that file

### Requirement: Working-tree diff view against branch merge-base
When viewing a file tab in branch-baseline diff mode, the viewer SHALL compare the current working-tree file against the file at the detected merge-base commit using GitLab MR-style diff rendering, including both committed branch changes and uncommitted edits. Files absent at the merge-base SHALL diff as added against `/dev/null`, and unchanged files SHALL display a clean-diff message.

#### Scenario: Diffing a committed change on a feature branch
- **WHEN** an artifact was modified and committed on a feature branch so `git diff HEAD` is clean, and the user views it in branch-baseline diff mode
- **THEN** the main pane renders the GitLab MR-style diff between the merge-base version and the current file

#### Scenario: Diffing a new artifact added on a feature branch
- **WHEN** an artifact (including a newly archived change artifact or an untracked draft) did not exist at the merge-base commit and the user views it in branch-baseline diff mode
- **THEN** the main pane renders the full file as an added diff against `/dev/null`

#### Scenario: Diffing a file with committed and uncommitted edits
- **WHEN** a file was modified in a branch commit and then edited again without committing
- **THEN** branch-baseline diff mode shows the combined changes from the merge-base commit to the live working-tree file
- **AND** subsequent live saves refresh the diff without losing the previous diff while reloading

#### Scenario: Diffing a file unchanged since merge-base
- **WHEN** the active file's working-tree content matches the merge-base commit
- **THEN** the main pane displays a message indicating there are no changes compared to the detected base ref

### Requirement: Diff base cycling outside Activity
Outside Activity, `d` SHALL default to `vs HEAD`, while `D` (or clicking `[diff: ...]` when multiple bases apply) SHALL cycle eligible bases (`vs HEAD`, semantic `vs main spec` on active deltas with a main spec, and `vs base branch` in Git), enabling the first alternate base if diff mode is off. Scroll position SHALL be preserved per tab and diff base, narrow panes SHALL shorten long semantic badges, and Help/footer hints SHALL describe `D`.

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
