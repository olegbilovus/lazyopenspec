# Design

## Context

See [proposal.md](proposal.md) for motivation and scope. `lazyopenspec` already includes the core engines required for semantic delta projection and lock-free merge-base reads:
- `spec.ApplyDelta(mainSpec, deltaSpec string) (string, bool)` in `internal/spec/apply.go` projects `RENAMED`, `REMOVED`, `MODIFIED`, and `ADDED` delta operations onto a main spec while preserving untouched requirements verbatim.
- `gitx.MergeBase` and `gitx.ReadTree` in `internal/gitx/baseline.go` execute read-only, lock-free Git commands (`GIT_OPTIONAL_LOCKS=0`, 3s timeout).
- `diffx.Unified` and `renderGitLabDiffWithMethod` render word-wrapped GitLab MR diffs with code-only selection metadata and CRLF normalization (`splitLines` normalizes `\r\n` to `\n`).

Currently, `spec.ApplyDelta` is only invoked by `activityDiffTexts` inside `[4] Activity`, `D` is a no-op outside Activity, and `diffContent` outside Activity only runs `git diff HEAD`.

## Goals / Non-Goals

**Goals:**
- Reuse `spec.ApplyDelta` and `diffx.Unified` + `renderGitLabDiffWithMethod` outside Activity without duplicating projection or diff-rendering logic.
- Perform Git base-branch resolution and baseline blob reads strictly on demand (zero added subprocesses during normal 5-second `ReadRepository` polling), using `GIT_OPTIONAL_LOCKS=0` and no network access.
- Support monorepo subdirectories, linked Git worktrees, non-Git directories (for semantic diffs), and macOS/Linux/Windows path and line-ending conventions.
- Preserve independent scroll offsets per diff base and avoid scroll jumps during async reloads.

**Non-Goals:**
- Adding a rendered Markdown "Preview Merged Spec" view or multi-delta combined preview (`Δ2+`).
- Adding a `--base-branch` CLI flag or running `git fetch` / modifying Git refs.
- Changing Activity's existing `d`/`D` Step vs Total semantics.

## Decisions

### 1. Diff base model and eligibility outside Activity
Add a `diffBase` enum (`diffBaseHEAD`, `diffBaseSpec`, `diffBaseBranch`) on `sessionState`, defaulting to `diffBaseHEAD` so `d` preserves its existing `vs HEAD` behavior everywhere.

- **Eligible bases per `(target, tab)`**:
  - Virtual tabs (`tb.problems`, `tb.history`, `tb.deletion`) or missing targets have no eligible diff bases (`D` is a no-op; no diff badge is shown in the tab bar).
  - Real file tabs always include `diffBaseHEAD`.
  - Active delta tabs include `diffBaseSpec` when a matching main spec exists for the target capability. A helper `deltaTargetCapability(t, tb)` resolves both:
    - `Changes` (non-archived): `deltaCapability(tb.key)` (`specs/<cap>/spec.md`).
    - `Specs` pending delta tab (`strings.HasPrefix(tb.key, "Δ ")`): `m.nativeID(t.spec.ID)`.
    - Archived changes (including archived deltas) are excluded from `diffBaseSpec` because archived deltas have already been merged into the main spec.
    - Target main spec lookup checks the delta's owner session snapshot (`owner.snap.FindSpec(capID)`, falling back to `m.viewSnapshot()`), ensuring linked-worktree deltas project against their own checkout's main spec.
  - Real file tabs in a Git repository (`owner.git.IsRepo`) include `diffBaseBranch`.
- **Effective base & graceful fallback**:
  - `effectiveDiffBase(t, tb)` returns `m.diffBase` if it is in `availableDiffBases(t, tb)`, otherwise `diffBaseHEAD`. Switching from an eligible delta tab to `proposal.md` falls back to `vs HEAD` without discarding `m.diffBase`, so returning to a delta tab restores semantic diff mode.
  - When `m.diffMode` is off, pressing `D` enables `m.diffMode = true` and selects the first non-HEAD base in `availableDiffBases(t, tb)` (`diffBaseSpec` on an eligible delta tab, else `diffBaseBranch` in a Git repo); if only `diffBaseHEAD` is available, `D` is a no-op.
  - When `m.diffMode` is on, pressing `D` or clicking the tab-bar `[diff: ...]` badge advances from `effectiveDiffBase(t, tb)` to the next entry in `availableDiffBases(t, tb)` (wrapping to `diffBaseHEAD`).

*Alternative considered:* Defaulting `d` to `vs main spec` on delta tabs. Rejected to keep `d` backward-compatible with existing `git-integration` expectations (`[diff vs HEAD]`) and consistent across all file tabs.

### 2. Lock-free branch merge-base detection and blob reading in `internal/gitx`
Extend `internal/gitx/baseline.go` with two cohesive, lock-free helpers (all commands run via `run` with `GIT_OPTIONAL_LOCKS=0` and the existing 3-second timeout):

1. `DetectBaseBranch(root string, siblingHeads []string) (BaseRef, error)`:
   - Verifies `HEAD` exists (`rev-parse --verify --quiet HEAD^{commit}`); if not, returns `BaseRef{NoCommits: true}` without error.
   - Resolves candidates in order:
     1. `origin/HEAD`: `git symbolic-ref --quiet --short refs/remotes/origin/HEAD` → verify commit → `MergeBase(root, head, ref)`.
     2. `main` / `origin/main`, then `master` / `origin/master`: if the current branch differs from `main`, check `main` then `origin/main`; if already on `main`, check `origin/main` so unpushed commits on `main` still diff cleanly against remote tracking. Apply the same rule for `master`.
     3. Linked-worktree shared ancestor: if `siblingHeads` contains a commit distinct from `head`, compute `MergeBase(root, head, siblingHead)` and return `Label: "shared base"`.
     4. If current branch is `main` or `master` and none of the above resolved, return `BaseRef{Label: currentBranch, OnBase: true}`. Otherwise return empty `BaseRef{}` (no base detected).
2. `ReadFileAtCommit(root, commit, absPath string) (content string, exists bool, err error)`:
   - Resolves Git toplevel via `repositoryPaths(root, false)` and computes `repoRel = filepath.ToSlash(rel)` relative to `top` (handling monorepo subdirectories and Windows separators).
   - Runs `git ls-tree -z --full-tree <commit> -- <repoRel>`. If empty or not a regular blob (skipping symlinks `120000`), returns `("", false, nil)`.
   - Reads the blob via `git cat-file blob <oid>` and returns `(content, true, nil)`.

### 3. In-memory unified diffing for branch baselines and on-demand caching
Rather than shelling out to `git diff <merge-base> -- <path>` (which skips untracked files and exhibits `--no-index` / `/dev/null` exit-code differences on Windows), branch-baseline diffs fetch the merge-base blob once via `DetectBaseBranch` + `ReadFileAtCommit` and run `diffx.Unified` against `tb.content` in memory:
- Works uniformly for committed branch changes, staged edits, unstaged edits, untracked drafts, and newly archived artifacts.
- `diffx.Unified` normalizes `\r\n` to `\n`, preventing false full-file diffs on Windows `core.autocrlf=true` checkouts.
- Caching the fetched baseline per `sessionState` (`branchBaselines map[string]branchBaselineMsg`, `branchBaselineReq map[string]bool`) keyed by `(path, owner.git.Head, siblingHeadsKey)` means live edits to the file on disk re-diff immediately in memory with zero additional Git subprocesses, while retaining the prior baseline during async loads so scroll position stays stable.
- Manual reload (`r`) clears `branchBaselines` (and `branchBaselineReq`) so updates to local `main` / `origin/main` that occur while `HEAD` is unchanged are picked up immediately on refresh.

*Alternative considered:* Running `DetectBaseBranch` inside `gitx.ReadRepository` on every 5-second poll. Rejected to avoid extra Git subprocesses on every tick when branch diff mode is not used.

### 4. Viewport keys, header badges, and narrow-width adaptation
- **`viewKey` & `contentKey`**:
  - When `m.diffMode` is true, `viewKey` appends `|<effBase>` so each diff base keeps its own scroll offset in `m.scroll` independently of other bases and of rendered Markdown mode.
  - `contentKey` appends `effBase`, plus the target main spec's `ModTime`/`len(Content)` for `diffBaseSpec` (so edits to the main spec refresh the semantic diff live) and the cached branch baseline's key/label/status for `diffBaseBranch`.
- **Tab bar & `headerHit`**:
  - Rename `headerHit.toggleDiffTotal` to `headerHit.cycleDiffBase` and dispatch to Activity's `m.diffTotal = !m.diffTotal` when `currentActivityVersion()` is active, or `m.cycleDiffBase()` outside Activity.
  - Badge format outside Activity: `[diff vs HEAD]` for `diffBaseHEAD`, `[diff: vs specs/<cap>/spec.md]` for `diffBaseSpec` (shortened to `[diff: vs main spec]` when the full badge exceeds `w/2`), and `[diff: vs <label>]` (or `[diff: vs base]` while loading) for `diffBaseBranch`.
- **Footer & Help**:
  - In `renderFooter`, when an eligible non-Activity file tab has multiple diff bases, show `D <next>` (`D main spec`, `D base`, or `D HEAD`) when diff mode is active (and in `panelMain` even before diff mode is toggled on, dropping gracefully on narrow widths via `joinFooterHints`).
  - Update `render_help.go` `d` and `D` descriptions concisely to cover both Activity and non-Activity diff bases.

## Risks / Trade-offs

- **[Risk] Base ref moves while `HEAD` stays unchanged** (e.g., user pulls `main` in another terminal) → Mitigation: `r` clears `branchBaselines`, and any linked-worktree `HEAD` change updates `siblingHeadsKey`, invalidating cached baselines automatically.
- **[Risk] Custom default branch (e.g. `develop`) without `origin/HEAD` or linked worktrees** → Mitigation: Explicitly report `"No base branch detected (checked origin/HEAD, main, master)."` instead of failing silently or guessing an arbitrary branch.
- **[Risk] Large blob in merge-base** → Mitigation: `ReadFileAtCommit` only runs on demand for the single currently viewed OpenSpec file (`openspec/` markdown/YAML artifacts) and shares the 3-second bounded timeout.
- **[Risk] Virtual tabs (`Problems`, `History`, conflict deletion)** → Mitigation: Explicitly exclude virtual tabs from diff base availability, tab-bar diff badge rendering, and `D` handling so diff mode never obscures diagnostics or history.
