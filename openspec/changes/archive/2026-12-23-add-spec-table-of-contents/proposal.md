# Proposal

## Why

Long OpenSpec files make it difficult to find a requirement or scenario. A table of contents at the top of the document gives users a direct route to each section while keeping the document in view.

## What Changes

- Generate an expanded table of contents above main specs and delta specs, with requirements and their scenarios.
- Group delta entries by operation and let users collapse or expand the table.
- Let users jump to headings with mouse or keyboard and keep the outline current during live edits.

## Capabilities

### New Capabilities

### Modified Capabilities

- `tui-document-viewing`: Adds a collapsible table of contents and heading navigation for spec and delta documents.

## Impact

The viewer gains `o` to focus the table of contents. Help and footer hints describe its controls. No CLI flags change. Mouse and keyboard behavior apply on macOS, Linux, and Windows.

Editing files, changing OpenSpec parsing/counting rules, and tables of contents for non-spec artifacts are out of scope. Generated entries never modify files in the watched directory.
