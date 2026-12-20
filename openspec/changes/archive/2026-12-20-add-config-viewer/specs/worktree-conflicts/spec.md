## ADDED Requirements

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
