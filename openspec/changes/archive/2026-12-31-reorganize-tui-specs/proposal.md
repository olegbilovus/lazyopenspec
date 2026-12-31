# Proposal: Reorganize and consolidate TUI specifications

## Why

`tui-document-viewing` has grown into a 23-requirement, 527-line catch-all covering document rendering, diffs, spec table of contents, spec history, Markdown links, and Markdown theme styling, while diff viewing is split across `git-integration` and `tui-document-viewing` and several specs have accumulated standalone follow-up requirements ("delta bloat"). Reorganizing these specifications into cohesive 3–12 requirement capabilities keeps every spec reviewable, simplifies future delta merges, and aligns spec boundaries with user-visible TUI subsystems without changing runtime behavior.

## What Changes

- Split `tui-document-viewing` into cohesive capabilities:
  - Keep core main-pane document rendering, tabs, config/metadata views, OpenSpec semantic Markdown highlighting, and Markdown link routing/picker in `tui-document-viewing` (consolidating `Workspace view configuration in Specs` into `Project and workspace config in Specs`).
  - Extract `tui-diff-viewing` to own all main-pane diff presentation, Git HEAD and branch merge-base diff views (moved from `git-integration`), diff base cycling, and semantic delta projection (consolidating `Diff base scroll memory and discoverability` into `Diff base cycling outside Activity`).
  - Extract `tui-spec-inspection` to own the document/spec table of contents and Spec History tab (consolidating standalone discoverability requirements into their parent behavior requirements).
- Extract `tui-theming` from `tui-navigation-and-layout` (color themes/Theme Picker, contrast/typography, OLED pure-black mode) and `tui-document-viewing` (`Palette-derived Markdown styling`).
- Consolidate standalone delta-bloat requirements without removing any behavior or scenarios:
  - In `tui-navigation-and-layout`, fold `Workspace status header indicator and Help legend` into `Compact status header and footer` and `Help overlay and keyboard hints`.
  - In `tui-search-and-filter`, fold `Search modal visual parity and excerpt match highlighting` into `Search visible repository content` and `Search controls and feedback`.
- Update `git-integration` to remain focused on lock-free Git execution, status refresh, dirty markers, and merge-base detection.

## Capabilities

### New Capabilities

- `tui-diff-viewing`: Main-pane GitLab MR-style diff rendering, working-tree diffs against HEAD and branch merge-base, diff base cycling (`d`/`D`), and semantic delta projection.
- `tui-spec-inspection`: Document and spec table of contents (`o`/`O`) and Spec History (`H`) navigation into Archive.
- `tui-theming`: Built-in color themes, live-preview Theme Picker (`t`), contrast and typographic hierarchy, opt-in pure-black OLED background mode (`b`), and palette-derived Markdown styling.

### Modified Capabilities

- `tui-document-viewing`: Remove extracted diff, spec inspection, and palette-derived Markdown styling requirements; consolidate project and workspace config viewing in Specs.
- `git-integration`: Move main-pane diff view requirements (`Working-tree diff view against HEAD` and `Working-tree diff view against branch merge-base`) to `tui-diff-viewing`.
- `tui-navigation-and-layout`: Remove extracted theme/contrast/OLED requirements and fold workspace header/Help legend details into existing header and Help requirements.
- `tui-search-and-filter`: Fold Search modal visual parity and excerpt match highlighting into existing search content and controls requirements.

## Impact

- **Keyboard shortcuts, CLI flags, and cross-platform behavior (macOS, Linux, Windows):** None. This is a pure specification reorganization; all existing keybindings, CLI flags, rendering rules, and macOS/Linux/Windows behaviors remain unchanged.
- **Read-only viewer model & out of scope:** No Go source code, tests, CLI flags, or archived OpenSpec changes (`openspec/changes/archive/`) are modified. Existing archives stay immutable; the newly extracted capabilities will start their Spec History from this reorganization change onward.
- **Specs & validation:** `openspec/specs/` gains three new capability directories (`tui-diff-viewing`, `tui-spec-inspection`, `tui-theming`) and updates four existing specs (`tui-document-viewing`, `git-integration`, `tui-navigation-and-layout`, `tui-search-and-filter`), bringing every spec in the repository into a 3–12 requirement range with zero lost scenarios.
