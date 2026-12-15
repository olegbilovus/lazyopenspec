# Design

## Context

`internal/gitx` reads Git status and diffs for a single checkout. `internal/spec` loads and validates an OpenSpec snapshot and can project a delta onto a main spec in memory. The UI polls each directory independently and presents the selected directory's snapshot. See [the proposal](proposal.md) for the user-facing scope.

## Goals / Non-Goals

- Keep each checkout's snapshot and Git context as the source for its artifacts, while providing a combined repository view with cross-worktree navigation.
- Identify overlaps from OpenSpec structure and observed Git history. Detecting arbitrary incompatibilities in prose or predicting all Git merge conflicts is outside this design.

## Decisions

### Discover linked worktrees and reuse the per-directory poller

Read `git worktree list --porcelain -z` through the existing bounded, lock-free Git runner. Group by the canonical Git common directory and the OpenSpec root's relative position within the worktree, so nested projects map to the corresponding location in each checkout. Canonical paths identify worktrees and avoid duplicate polling when the user explicitly opens an already discovered checkout.

Discover worktrees on opening a repository and reconcile them at the existing Git refresh cadence. Track accessible non-bare worktrees, including detached worktrees. Keep each worktree's disk paths and Git context attached to its own snapshot. The repository view composes those snapshots while the Session Switcher continues to select individual worktrees. A worktree selection focuses that source within the combined repository view. Independently supplied directories keep their existing local loading path if discovery fails.

Requiring the user to open each directory manually was considered. Automatic discovery also follows worktrees created after the viewer starts, which is common when agents start new tasks.

### Compare operations by the element they affect

Reuse the existing delta and main-spec parsing rules. Build comparison data that records each operation, its source location, and the requirement content and scenarios needed to identify the exact overlap. Index by capability and requirement, including both names for renames. Use the existing validation rules for requirement name matching and fenced Markdown. Preserve the existing count parsers and validation reporting contracts.

Compare a delta's full requirement replacement with its own main spec to identify changed or dropped scenarios. Report overlapping scenario edits when that comparison supplies the detail. A pair of different replacement blocks on one requirement merits an overwrite warning even when their changed scenarios differ. Identical replacements do not create an overwrite warning by themselves. Competing additions and renames can still collide on a name regardless of body content. Group scenarios and operations from the same pair on the same requirement into a single finding, with the related locations as details.

The alternative of comparing only paths would miss two deltas with different paths that target the same requirement. It would also warn about harmless edits to separate requirements in one spec.

### Use Git ancestry for direct edits and inherited drafts

Use the merge base of the participating worktree heads as the common reference. Cache baseline data by commit identity and reuse comparisons when the participating snapshots and heads are unchanged. Compare the baseline main spec with each worktree's observed file contents to include committed and working-tree changes. Keep stable file and baseline references for deletion diffs. Compare direct main-spec changes with edits from other worktrees, including active deltas. A missing file is a deletion only if it exists at the baseline and the checkout was read successfully.

Compare same-ID drafts with the shared ancestor's change artifacts to recognize inherited copies. Collapse identical inherited copies and keep their sources for navigation. When copies diverge, compare each copy's independent operations so the portion inherited unchanged does not conflict with itself. Keep separately created drafts distinct even if their directory names match. Comparing each worktree only with its own HEAD was considered. That comparison would miss committed edits and could not establish which draft content was shared.

### Keep the Problems tab and route actions to their source

Render the combined Changes and Specs lists from origin-aware data. Show branch labels and retain each worktree's identity for tabs, selection, and diff requests. Count an overlapping pair on one affected element once in the header, even when it appears under several items. A conflict entry in Problems names both operations and exposes two selectable sources. Reuse normal file navigation for present artifacts and render an ancestor-to-empty diff for a deleted spec. Ordinary validation continues to run against each worktree's own main specs.

Use terminal display width for directory labels in the combined view. Fall back to the final path component when a full path does not fit. In `x`, wrap the full user-facing directory path over as many lines as needed and make wrapped lines scrollable. Keep every line in a wrapped path associated with the same selectable worktree. A new overlay was considered, but the Problems tab and Session Switcher already provide the right entry points.

## Risks / Trade-offs

- A poll can run while an agent replaces a file or removes a worktree. Use reliable file presence checks for deletions and refresh findings when the next usable snapshot arrives.
- Worktree heads, Git ancestry, and file content can change independently. Recompute affected comparisons on snapshot or Git-state changes and reuse parsed content and baselines elsewhere. Keep discovery and comparisons off the UI update path.
- Shallow or unrelated history and transient Git failures can leave a baseline unavailable. Keep usable delta comparisons and rely on confirmed ancestry for baseline-dependent findings.

## Migration Plan

The viewer derives repository groups and conflicts in memory from the current checkouts. Existing invocations continue to load the requested directory, and there is no persisted state to migrate.
