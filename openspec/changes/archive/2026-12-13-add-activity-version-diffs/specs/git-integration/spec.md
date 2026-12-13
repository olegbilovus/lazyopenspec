## MODIFIED Requirements

### Requirement: Working-tree diff view against HEAD
When viewing an item from Specs, Changes, or Archive, pressing `d` SHALL toggle diff mode (`[diff vs HEAD]`) in the main pane for the active file tab. The viewer SHALL display `git diff HEAD` output rendered in GitLab MR style (header bar with stats, dual line numbers, tinted red/green row backgrounds, and inline word-level highlights), diff untracked files (or repos with no commits) against `/dev/null`, and retain the previous diff while a refreshed diff loads.

#### Scenario: Diffing a modified tracked artifact
- **WHEN** the user presses `d` while viewing a modified tracked `proposal.md` from Changes or Specs
- **THEN** the main pane displays the GitLab MR-styled unified diff against `HEAD`

#### Scenario: Diffing an untracked artifact
- **WHEN** the user presses `d` while viewing an untracked `design.md` from Changes
- **THEN** the main pane displays the full file contents as an added diff against `/dev/null`

#### Scenario: Diffing a clean file
- **WHEN** the user presses `d` while viewing a file with no uncommitted changes from Specs or Changes
- **THEN** the main pane displays a message indicating there are no uncommitted changes for that file
