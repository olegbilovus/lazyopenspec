# Design

## Context

The Bubble Tea model already recalculates geometry on resize and clamps list cursors to their visible rows. Portrait layout reserves a third of the body for the lists. The detail pane assumes five inner header rows, and its rendering, viewport sizing, and mouse handlers rely on fixed row offsets. See the [proposal](proposal.md) and [behavior spec](specs/tui-navigation-and-layout/spec.md).

## Goals and non-goals

- Keep resize, focus, and hit testing consistent across layouts while reusing the existing list and document state.
- Keep the active list and live preview visible together at the short-split reference size.
- List filtering and persistent layout preferences remain separate work.

## Decisions

### Base Auto on width and fit the stack to the available rows

Keep the 84-column breakpoint and remove the minimum height from Auto. Preserve the precedence of the explicit and manually pinned modes, and let zoom continue to give the entire body to the detail pane. A height gate keeps short splits side by side even when the document would benefit from the full width.

Use the existing portrait allocation while it can fit three inactive titles and an active panel with borders and at least one item row. That takes six navigation rows. Below that budget, use one switcher row and give the rest of the navigation space to the active list without its box borders. At 80×24 the existing stack has seven navigation rows. At 60×16 the compact stack has four, leaving three list rows below the switcher. Clamp all regions to the body at smaller sizes and reserve a document row whenever header, footer, and navigation can also fit.

Reuse the current panel IDs, cursors, and selected item IDs. The list that drives the preview remains visible when the detail pane has focus. Section clicks use the same focus path as keyboard navigation, and row clicks and wheel scrolling use the active list's actual content rectangle. A full-screen list/detail toggle would cost the live preview while browsing.

### Calculate the detail rows with the pane geometry

Use the full detail header when a stacked main pane can fit its five header rows, two borders, and at least eight document rows. Below that budget, keep the item in the pane title, pack essential diagnostics into a metadata row, and keep the artifact tab bar with its overflow controls. Omit secondary detail metadata and the divider in this compact header.

Store the metadata, tab, and document row positions in the layout used by both rendering and input. Route chip and tab clicks, tab-bar wheel cycling, Problems-row clicks, and drag selection through those positions. Reuse scroll memory keyed by item, artifact, and diff mode. Clamp the offset after reflow and preserve the existing cancellation of text selection on resize. Separate render and input offsets would risk routing clicks to stale rows after a mode change.

### Fit whole header and footer segments

Measure segments in terminal cells. Shorten the path to the repository name before omitting optional branch, activity, and repository statistics. Give conflicts, errors, and the session indicator compact forms as needed. Derive the session hit range from the fitted header. Whole-segment fitting keeps status counts readable and prevents a clipped badge from exposing an invisible click target.

Reserve footer space for active feedback and Help, then fit the highest-priority actions for the current focus. Reuse the existing view-specific hints, including the Problems tab's open-file action and selection controls. Keep the existing error message behavior. Truncating the assembled footer can split a hint or cut off Help.

## Risks and trade-offs

- Narrower wrapping can shift the visible passage even with the same scroll offset. Preserve the existing offset semantics and clamp to the reflowed document.
- Very short panes magnify layout errors. Verify that navigation, metadata, tabs, and document rectangles agree with rendered rows and stay within the window, including when zoom hides navigation.
- Long names, wide characters, and ANSI styling affect display widths. Verify clipping and mouse hit ranges in terminal cells.

## Migration plan

Auto adopts the width-only breakpoint on upgrade. Users who prefer a fixed layout can continue using `--portrait never` or `--portrait always`. No stored state needs migration.
