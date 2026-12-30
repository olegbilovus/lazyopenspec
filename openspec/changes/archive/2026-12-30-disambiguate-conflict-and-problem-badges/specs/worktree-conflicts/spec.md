## MODIFIED Requirements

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
