# worktree-conflicts Specification

## Purpose

Give users a single view of active OpenSpec work across linked Git worktrees and surface overlapping edits before agents apply their changes.

## Requirements

### Requirement: Combined view of linked worktrees
The viewer SHALL discover accessible local Git worktrees for the same repository and show their active changes and specs in a combined view. Each change and spec variant SHALL identify its source branch or detached commit and worktree. The viewer SHALL group only corresponding OpenSpec roots within that repository.

#### Scenario: Linked worktrees appear together
- **WHEN** the user opens a checkout and another linked worktree has an active change under the corresponding OpenSpec root
- **THEN** the Changes list includes that change with its source branch and worktree, and the Specs view shows pending deltas from both checkouts
- **AND** opening an artifact uses its source worktree

#### Scenario: Worktrees change while the viewer is open
- **WHEN** an accessible worktree is added or an existing worktree becomes unavailable
- **THEN** a subsequent refresh updates the combined view and its conflict indicators without a restart

#### Scenario: Identical inherited drafts
- **WHEN** two linked worktrees inherited an active change of the same ID and have identical artifacts for that change
- **THEN** the combined view shows one change with both source worktrees and reports no conflict between those copies

#### Scenario: Inherited draft edited independently
- **WHEN** two linked worktrees independently edit the same inherited change
- **THEN** the viewer shows the divergent versions with their source worktrees and checks their independently edited operations for overlap

#### Scenario: Separate repositories or unavailable Git
- **WHEN** an open directory has no usable Git metadata or is a separate clone of another open repository
- **THEN** its OpenSpec changes remain in their own repository view, with local conflict detection available

### Requirement: Conflict detection for active changes
The viewer SHALL check active spec deltas in the combined repository view for operations that overlap the same requirement. It SHALL detect competing additions, edits, removals, and renames, including affected scenarios where the main spec gives enough detail. It SHALL report a possible overwrite when two deltas replace the same requirement with different content.

#### Scenario: Two changes modify the same scenario
- **WHEN** two active changes propose different edits to the same scenario under the same requirement
- **THEN** the viewer reports a conflict naming the capability, requirement, scenario, and both changes

#### Scenario: One change drops a scenario another edits
- **WHEN** one active delta omits a scenario that exists in its main spec and another active change edits that scenario
- **THEN** the viewer reports the scenario removal and edit as a conflict

#### Scenario: Different scenarios within one replacement block
- **WHEN** two active deltas modify different scenarios using full replacements of the same requirement
- **THEN** the viewer warns that applying either replacement can overwrite the other edit

#### Scenario: Removal or rename overlaps a requirement edit
- **WHEN** an active change edits a requirement another active change removes or renames
- **THEN** the viewer reports the overlap and includes the new name for a rename

#### Scenario: Two operations claim the same requirement name
- **WHEN** two active changes add a requirement with the same name or an addition and a rename claim the same destination
- **THEN** the viewer reports the competing operations

#### Scenario: Different requirements in one spec
- **WHEN** two active changes modify separate requirements in the same capability
- **THEN** the Spec view shows both pending deltas without a conflict for those edits

#### Scenario: Unfinished or archived change
- **WHEN** a change has only a proposal, a delta has no usable operations yet, or its only delta is archived
- **THEN** that change contributes no active-delta operations to conflict detection

### Requirement: Conflicts with direct spec changes
The viewer SHALL use a shared Git ancestor to check for overlapping direct edits to main specs across worktrees and overlaps with active deltas from another worktree. The comparison SHALL include committed and working-tree edits. The viewer SHALL conclude that a spec was deleted only when it can confirm that the spec existed in the shared baseline and is absent from an accessible checkout.

#### Scenario: Deleted spec targeted by a pending change
- **WHEN** one worktree deletes a main spec and a different worktree has a pending delta targeting it
- **THEN** the viewer reports the deletion conflict and lets the user open the deletion diff and the pending delta

#### Scenario: Committed direct edit overlaps a pending scenario edit
- **WHEN** one worktree commits a change to a main spec scenario and another worktree proposes a different edit to the same scenario
- **THEN** the viewer reports the committed direct edit and pending edit as a conflict

#### Scenario: Missing baseline or inaccessible source
- **WHEN** the viewer cannot establish a shared baseline or read the other checkout reliably
- **THEN** it continues showing conflicts it can establish and does not report a direct edit or deletion based on the missing evidence alone

### Requirement: Live conflict indicators and source navigation
The viewer SHALL show distinct conflicts in headers (`N conflicts`, or `⇄N` in ultra-narrow headers) and mark affected Changes and Specs rows with a clickable compact `⇄N` conflict badge left of validation and `PDST`/requirement metadata so columns stay aligned, documented in `?` Help. The Problems tab SHALL describe both sides (operation, branch/commit, worktree, file, line). Selecting a source with `enter` or click SHALL open it in its worktree with capability-qualified ad-hoc tab labels.

#### Scenario: One conflict affects several rows
- **WHEN** two changes conflict on a requirement within one spec
- **THEN** both change rows and the spec show a clickable `⇄1` conflict badge aligned to the left of `PDST` / requirement counts, and the repository header counts the conflict once
- **AND** clicking the `⇄1` badge or opening the item's conflict indicator shows both sources in the Problems tab

#### Scenario: Conflict badge preserves Changes column alignment
- **WHEN** the Changes list contains both clean changes and changes with conflicts
- **THEN** the `PDST` indicators, task progress bars, and task counts stay vertically aligned flush-right across all rows
- **AND** the `?` Help legend explains `⇄N` on rows and `N conflicts` in headers

#### Scenario: Conflict and warning badges remain distinct on the same row
- **WHEN** a change or spec row has both one worktree conflict and one validation warning
- **THEN** the row displays `⇄1` for the conflict and `!1` for the warning so the two markers remain visually distinct even without color

#### Scenario: Opening an ad-hoc conflict source tab shows its capability
- **WHEN** the user selects a conflicting delta or main spec source from another worktree in the Problems tab and presses `enter`
- **THEN** the opened ad-hoc tab label includes the capability name alongside the source branch and directory (for example `Δ user-auth [fix/auth-hardening project-alpha-wt-conflict]` or `Deleted deleted-spec [fix/auth-hardening project-alpha-wt-conflict]`)

#### Scenario: Conflict clears after a save
- **WHEN** a source file is updated so that the overlap is resolved
- **THEN** the corresponding conflict entry and counts update on the next successful refresh

### Requirement: Worktree directory path display
The combined view SHALL show the last directory name when the full directory path will not fit. The Session Switcher opened with `x` SHALL show each worktree's full directory path, wrapping it onto additional lines as needed, preferring directory separator boundaries when a component fits, and allowing the user to reach every line in a short terminal.

#### Scenario: Long path in the combined view
- **WHEN** the path to a worktree exceeds the available width in the combined view
- **THEN** the directory label shows the final folder name, with the branch or detached commit available to distinguish otherwise identical folder names

#### Scenario: Long path in the Session Switcher
- **WHEN** the user presses `x` and a worktree path exceeds the width of the switcher
- **THEN** the full path wraps without elision and all its lines remain accessible
- **AND** selecting the row opens the associated worktree

#### Scenario: Wrapping at directory boundaries
- **WHEN** a switcher path `/home/user/project` wraps in a ten-cell path area
- **THEN** it displays as `/home/`, `user/`, and `project` on successive rows, preserving every path character
- **AND** a component too wide to fit on one row wraps at grapheme boundaries without eliding characters

### Requirement: Single project config in the combined worktree view
In a combined view of linked worktrees, the Specs list SHALL show at most one config row, taken from the checkout the user opened. Configs in other linked worktrees SHALL NOT be listed, SHALL NOT carry a branch label, and SHALL NOT take part in conflict detection or conflict markers.

#### Scenario: Linked worktrees each have a config
- **WHEN** the user opens a checkout and two linked worktrees each have their own `openspec/config.yaml`
- **THEN** the Specs list shows exactly one config row at the top, for the opened checkout
- **AND** it has no source-branch label

#### Scenario: Other worktree edits its config
- **WHEN** a linked worktree edits its own config while the user views the opened checkout
- **THEN** no config row, Activity entry, or conflict marker appears for that edit

#### Scenario: Opened checkout has no config
- **WHEN** only a linked worktree has a config and the opened checkout has none
- **THEN** the Specs list shows no config row
