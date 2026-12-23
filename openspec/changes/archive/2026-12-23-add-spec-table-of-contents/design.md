# Design

## Context

The main pane renders Markdown into viewport rows with per-view scroll memory, selection metadata, link hit testing, and search highlights. Main specs and delta artifacts are classified separately from other files. Existing structural parsing extracts requirement and scenario names for validation and ignores fenced examples.

## Goals / Non-Goals

**Goals:** Navigate the active spec's actual headings while retaining existing document behavior and live updates.

**Non-Goals:** A separate panel, a persistent file index, editing OpenSpec files, or changing the CLI-compatible counters.

## Decisions

- Build the table from the active spec's content, using the existing structural parsing rules where they cover the needed headings and source locations. Preserve document order and distinguish duplicate headings by occurrence and source position. Extend parsing without changing existing validation or counts. For deltas, preserve operation group order and represent rename pairs as source and destination.
- Place the generated table above the rendered Markdown in the scrollable main viewport, with a single expanded/collapsed control. Keep its rows as UI metadata rather than document text so copy, Markdown link hit testing, and repository search remain tied to the actual artifact.
- Track expansion by session and source file identity, including worktree and historical version where applicable. Keep focus and selected entry separate from ordinary document navigation. Use `o` to focus the table header, `j`/`k` or arrows to move, Enter to activate, and Escape to leave table focus. Returning from a jump scrolls normally.
- Associate parsed source headings with rendered viewport positions using stable per-heading markers or equivalent render metadata. Match by identity and occurrence, not heading text alone. Recompute positions on reflow, resize, theme change, tab switch, and live edit. Remove any render markers before displaying or copying.
- Preserve the visible document anchor when expansion or a live update shifts rows. If the selected table entry disappears, move to the nearest surviving entry or header. Search result jumps, text selection, and link activation must account for the table's added viewport rows.

## Risks / Trade-offs

- Markdown rendering and wrapping can change row counts. Tests must cover repeated headings, inline formatting, wide characters, and narrow layouts.
- Long outlines occupy viewport space until collapsed. Keep all entries scrollable and make the collapse control reachable even when the document is scrolled.
- Historical Activity views and linked worktrees can share file names. Key state and navigation by actual source identity and version.

## Migration Plan

No persistent data or file format changes. Reverting the release removes the generated UI.
