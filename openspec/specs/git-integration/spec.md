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
When viewing an item from Specs, Changes, or Archive, pressing `d` SHALL toggle diff mode (`[diff vs HEAD]`) in the main pane for the active file tab. The viewer SHALL display `git diff HEAD` output using the [main pane diff rendering rules](../tui-document-viewing/spec.md), diff untracked files (or repos with no commits) against `/dev/null`, and retain the previous diff while a refreshed diff loads.

#### Scenario: Diffing a modified tracked artifact
- **WHEN** the user presses `d` while viewing a modified tracked `proposal.md` from Changes or Specs
- **THEN** the main pane displays the GitLab MR-styled unified diff against `HEAD`

#### Scenario: Diffing an untracked artifact
- **WHEN** the user presses `d` while viewing an untracked `design.md` from Changes
- **THEN** the main pane displays the full file contents as an added diff against `/dev/null`

#### Scenario: Diffing a clean file
- **WHEN** the user presses `d` while viewing a file with no uncommitted changes from Specs or Changes
- **THEN** the main pane displays a message indicating there are no uncommitted changes for that file

### Requirement: Branch merge-base detection
When branch-baseline diff mode is active in a Git repository, the viewer SHALL auto-detect a merge-base commit using local refs only with `GIT_OPTIONAL_LOCKS=0` and bounded timeouts, checking `origin/HEAD`, then `main` (`origin/main` when on `main`), then `master` (`origin/master` when on `master`), and finally the shared ancestor of linked worktrees. No CLI override flag or network access SHALL be required.

#### Scenario: Feature branch detects origin/HEAD or main merge-base
- **WHEN** the repository is on a feature branch diverged from `origin/HEAD` or local `main` and the user views a file in branch-baseline diff mode
- **THEN** the viewer resolves the merge-base commit without taking `.git/index.lock` or accessing the network
- **AND** the diff badge and header identify the detected base ref

#### Scenario: Local branch already on default branch with no remote divergence
- **WHEN** the repository is on `main` (or `master`) with no remote tracking base and no linked worktree with a distinct ancestor
- **THEN** the main pane displays a clear message stating the checkout is already on the base branch

#### Scenario: Linked worktrees with custom branch names fall back to shared ancestor
- **WHEN** linked worktrees use custom branch names without `origin/HEAD`, `main`, or `master`
- **THEN** the viewer computes the merge-base between the file's worktree `HEAD` and a sibling worktree `HEAD` and uses it as the branch baseline

#### Scenario: Repository with no commits yet
- **WHEN** branch-baseline diff mode is selected in a Git repository with an unborn `HEAD`
- **THEN** the main pane displays a message indicating branch-baseline diff is unavailable because there are no commits yet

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
