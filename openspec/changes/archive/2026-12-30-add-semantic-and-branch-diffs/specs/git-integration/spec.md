# Spec Delta

## ADDED Requirements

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
