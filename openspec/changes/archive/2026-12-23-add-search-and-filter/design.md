# Design

## Context

Snapshots already hold artifact content and the combined repository view identifies worktree sources. Navigation state, scroll offsets, and document selection are per session. Markdown is rendered and wrapped for the active viewport, and its visible text can differ from source.

## Goals / Non-Goals

**Goals:** Keep search responsive during polling and ensure every result can be located in the displayed document.

**Non-Goals:** Indexing arbitrary repository files, searching all sessions, regex queries, and persisting queries across application restarts.

## Decisions

- Keep per-panel filters as view state, preserving stable item identities independently of list indexes. Apply filtering after existing ordering and grouping, including Activity version rows. Empty states and config-row ordering remain explicit.
- Use the existing text input component for search and filter entry. Reserve `/` for the focused list and `ctrl+f` for repository search. While input has focus, ordinary keys go to the input rather than global shortcuts.
- Search a normalized representation of rendered document text, removing terminal escape sequences and layout padding while retaining a mapping to visible graphemes. Match across soft wraps without treating their padding as content. Recompute mappings when width, theme, or artifact content changes. This makes links, Unicode, wrapping, and highlight coordinates correspond to what is rendered. Raw Markdown search was considered but can return hidden syntax that cannot be highlighted.
- Build results from immutable repository snapshots and source identities, including linked-worktree paths. Perform expensive rendering or matching outside the UI event loop, discard stale results by snapshot and query generation, and reuse cached results where valid. Order results deterministically by item, artifact, then text position.
- Search results open the exact item and tab and use a separate highlight from document selection. Preserve the result identity and original list selection independently of filters. Temporarily reveal a selected search result if a list filter would hide its item, without changing that filter.
- While search is open or a result highlight is active, suppress Follow navigation but continue recording events and refreshing search. Resuming ordinary navigation clears the highlight and restores normal Follow behavior.

## Risks / Trade-offs

- Rendering every artifact can be costly in a large archive. Process work asynchronously, reuse rendered output, cancel obsolete work, and show progress.
- Width-dependent wrapping and transformed Markdown complicate match mapping. Test graphemes, styled spans, link labels, tabs, whitespace, and cross-row matches at multiple widths.
- Combined worktrees and live updates can invalidate a result while it is being opened. Re-resolve the source against the latest snapshot and select the nearest surviving result if it disappeared.
- Search and selection styles can overlap. Keep their state separate and verify clipboard extraction and link hit testing.

## Migration Plan

No stored state or file format changes. Reverting the release removes the controls without migrating repository data.
