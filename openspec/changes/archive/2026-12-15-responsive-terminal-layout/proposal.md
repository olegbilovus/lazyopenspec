# Proposal

## Why

Auto portrait mode requires at least 46 rows, so narrow terminal splits such as 80×24 stay side by side and leave little width for markdown and diffs. The stacked layout should make better use of narrow terminals while keeping the selected item and its live preview visible in short splits.

## What Changes

- In `--portrait auto`, stack navigation above the full-width detail pane at 84 columns or fewer, including in short terminals. Restore the side-by-side layout when the terminal widens. Keep the current focus, selected item, artifact tab, and diff mode across the transition, and retain the reading position as closely as reflow allows.
- In short stacked layouts, use a compact section switcher above a few rows of the active list so users can browse Changes, Specs, Archive, and Activity while the detail pane continues to preview their selection. Treat 80×24 and 60×16 as reference sizes for usability.
- At constrained sizes, prioritize the repository name, conflict and error counts, and the session switcher when present in the status header. Keep contextual actions and `? help` visible in the footer by dropping lower-priority hints first.
- Use a shorter detail header when vertical space is tight. Remove the repeated change name where it already appears in the pane title, and keep artifact tabs and relevant Problems and conflict actions accessible.

## Capabilities

### New Capabilities

### Modified Capabilities

- `tui-navigation-and-layout` covers the revised Auto portrait trigger, navigation and live preview in short splits, and compact status, detail, and shortcut rows.

## Impact

- Applies to terminal layout, viewport sizing, and mouse hit targets on macOS, Linux, and Windows. Update the README and CLI help to describe the Auto behavior.
- Preserve existing keyboard shortcuts, including the `v` layout toggle and `z` zoom, and the `--portrait auto`, `always`, and `never` flag values.
- List filtering is deferred. This change stays within the viewer's read-only scope.
