# Design: Reorganize and consolidate TUI specifications

## Context

See [proposal.md](proposal.md) for motivation. All 12 existing specifications under `openspec/specs/` describe implemented, tested behavior of `lazyopenspec`. Four specs (`tui-document-viewing`, `git-integration`, `tui-navigation-and-layout`, and `tui-search-and-filter`) have grown overlapping boundaries or standalone follow-up requirements accumulated across archived changes. Meanwhile, `openspec/changes/archive/` serves as an immutable historical record and drives `lazyopenspec`'s Spec History index via capability folder names (`internal/ui/view_index.go`).

## Goals / Non-Goals

**Goals:**
- Bring every specification under `openspec/specs/` into a cohesive 3–12 requirement range with zero lost behavior or scenarios.
- Establish clear ownership boundaries between Git plumbing (`git-integration`), main-pane diff presentation (`tui-diff-viewing`), spec inspection tools (`tui-spec-inspection`), theming (`tui-theming`), core document viewing (`tui-document-viewing`), and navigation/layout (`tui-navigation-and-layout`).
- Ensure every new and modified requirement passes `openspec validate --strict` (including the 500-character requirement description ceiling and 50+ character `## Purpose` sections on new capabilities).
- Keep all cross-spec Markdown links valid and leave `openspec/changes/archive/` untouched.

**Non-Goals:**
- Changing any Go implementation, CLI flags, keybindings, or tests.
- Rewriting or relocating archived changes under `openspec/changes/archive/`.
- Merging already-cohesive smaller specs (`tui-problems`, `tui-sessions`, `tui-text-selection`).

## Decisions

### 1. Split `tui-document-viewing` into three capabilities plus `tui-theming`
- **Choice:** Extract `tui-diff-viewing` (diff rendering, HEAD/merge-base views, diff base cycling, semantic delta projection), `tui-spec-inspection` (table of contents and Spec History), and `tui-theming` (color themes, Theme Picker, contrast/typography, OLED black, palette-derived Markdown styling). Keep Markdown links (`Open artifacts and Markdown links`, in-app routing, `#fragment` anchors, Link Picker) and `OpenSpec semantic Markdown highlighting` inside `tui-document-viewing`.
- **Rationale:** Leaves `tui-document-viewing` at 10 requirements (core rendering, tabs, config/metadata, semantic Markdown, and links) without creating tiny 3-requirement micro-specs for links alone. `tui-diff-viewing` (5 reqs), `tui-spec-inspection` (5 reqs), and `tui-theming` (4 reqs) each own a cohesive UI subsystem that evolves independently.
- **Alternative considered:** Extracting `tui-markdown-links` separately right now. Deferred because `tui-document-viewing` already sits comfortably at 10 requirements once diffs, TOC/History, and palette styling move out.

### 2. Move main-pane Git diff view requirements from `git-integration` into `tui-diff-viewing`
- **Choice:** Move `Working-tree diff view against HEAD` and `Working-tree diff view against branch merge-base` from `git-integration` to `tui-diff-viewing`, keeping `Optional lock-free git execution`, `Branch and uncommitted status refresh`, `Uncommitted item and tab markers`, and `Branch merge-base detection` in `git-integration`.
- **Rationale:** Previously `git-integration` had to cross-link into `tui-document-viewing` for diff rendering rules while diff base cycling lived in `tui-document-viewing`. Concentrating all main-pane diff presentation in `tui-diff-viewing` cleanly separates Git plumbing/status from TUI diff UX.

### 3. Consolidate standalone delta-bloat requirements in place
- **Choice:** Fold standalone discoverability/visual-parity/workspace-tweak requirements into their parent behavioral requirements while retaining every scenario verbatim (and keeping each requirement description <= 500 characters for `--strict` validation):
  - `Table controls are discoverable` → `Collapse and navigate the table`
  - `Spec history discoverability and view boundaries` → `Spec history tab and header chip` and `Spec history content and Archive navigation`
  - `Diff base scroll memory and discoverability` → `Diff base cycling outside Activity`
  - `Workspace view configuration in Specs` → `Project and workspace config in Specs` (renamed from `Project config in Specs`)
  - `Workspace status header indicator and Help legend` → `Compact status header and footer` and `Help overlay and keyboard hints`
  - `Search modal visual parity and excerpt match highlighting` → `Search visible repository content` and `Search controls and feedback`
- **Rationale:** Future delta changes can target one cohesive requirement per concern rather than appending isolated follow-up headings.

### 4. Preserve existing spec names and immutable archive history
- **Choice:** Keep existing capability IDs (`tui-document-viewing`, `git-integration`, `tui-navigation-and-layout`, `tui-search-and-filter`) rather than renaming them, and do not modify `openspec/changes/archive/`.
- **Rationale:** Existing Spec History stays attached to the kept capabilities, archived proposals/designs remain internally consistent, and archiving this change gives `tui-diff-viewing`, `tui-spec-inspection`, and `tui-theming` a clean initial Spec History entry.

### 5. Update existing main spec `## Purpose` summaries during apply/sync
- **Choice:** Because OpenSpec delta sync ignores `## Purpose` on existing capabilities, update the `## Purpose` lines of `openspec/specs/tui-document-viewing/spec.md`, `openspec/specs/git-integration/spec.md`, and `openspec/specs/tui-navigation-and-layout/spec.md` directly after syncing the deltas so their summaries reflect their narrower scopes.

## Risks / Trade-offs

- **[Risk] New specs lack pre-split archive history in `lazyopenspec`'s History tab** → Accepted trade-off; pre-split deltas remain accessible under `tui-document-viewing`, `git-integration`, and `tui-navigation-and-layout`, and this archived change documents the provenance of the new specs.
- **[Risk] Consolidating requirements accidentally drops a clause or scenario** → Mitigation: Preserve every scenario verbatim and verify scenario counts before and after sync, plus run `openspec validate --specs --strict` and `go test -race ./...`.
