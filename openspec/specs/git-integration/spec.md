# git-integration Specification

## Purpose
Covers optional, lock-free git status reporting, dirty file markers, and working-tree diff viewing for OpenSpec artifacts.

## Requirements

### Requirement: Optional lock-free git execution
All git commands executed by the viewer MUST run with `GIT_OPTIONAL_LOCKS=0` and a bounded command timeout so the viewer never acquires `.git/index.lock` or blocks concurrent git operations. If `git` is unavailable or the watched root is not inside a git repository, the viewer SHALL continue operating without git status or diffs.

#### Scenario: Repository without git
- **WHEN** the watched directory is not inside a git repository
- **THEN** the viewer loads and displays OpenSpec files normally without branch or dirty markers
- **AND** toggling diff mode displays a message indicating diff is unavailable

#### Scenario: Concurrent agent git commit
- **WHEN** the viewer refreshes git status or fetches a diff while an agent runs `git add` or `git commit`
- **THEN** the viewer's git commands run with `GIT_OPTIONAL_LOCKS=0` so they do not contend for `.git/index.lock`

### Requirement: Branch and uncommitted status refresh
In a Git repository, the viewer SHALL display the current branch (or `@<short-sha>` for detached HEAD) and the uncommitted file count in the header. The count SHALL use Git porcelain status for uncommitted and untracked files under `openspec/`. The viewer SHALL refresh status on snapshot updates and every 5 seconds, with at most one status refresh in flight per session. Linked worktree discovery MAY run concurrently with that refresh.

#### Scenario: Detached HEAD repository
- **WHEN** the watched repository is on a detached HEAD commit
- **THEN** the header displays `@` followed by the short commit hash

#### Scenario: Uncommitted files under openspec
- **WHEN** 3 files under `openspec/` are modified or untracked
- **THEN** the header displays `+3 uncommitted` next to the branch name

### Requirement: Uncommitted item and tab markers
The viewer SHALL display dirty markers on list rows and file tabs for uncommitted files under `openspec/`: `+` for untracked or newly added files, `-` for deleted files on tabs, and `M` for modified files. For change and archive directory rows, `M` SHALL take precedence over `+` if the directory contains both modified and untracked files.

#### Scenario: Untracked new change directory
- **WHEN** all files in a newly drafted change directory are untracked (`??`)
- **THEN** the change row and its artifact tabs display `+`

#### Scenario: Change with both modified and untracked artifacts
- **WHEN** a change directory contains one modified tracked file and one untracked file
- **THEN** the change row displays `M` while the individual tabs reflect each file's own status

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
