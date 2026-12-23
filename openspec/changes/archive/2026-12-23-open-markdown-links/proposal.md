# Proposal

## Why

Markdown links look actionable, but clicking them only starts text selection. Readers cannot follow references to files or websites from the viewer.

## What Changes

- Highlight Markdown links and activate them with Ctrl+click; retain ordinary click and drag selection.
- Open existing local file targets in the configured editor, resolving relative paths from the source document, including in linked worktrees and outside `openspec`.
- Open HTTP and HTTPS links in the default browser on the machine running the viewer; report failures and unsupported targets clearly.
- Document the gesture and terminal compatibility; test it against a representative fixture before finalizing the interaction.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `tui-navigation-and-layout`: activate rendered Markdown links with Ctrl+click.

## Impact

The Markdown renderer, mouse handling, editor integration, help, and tests are affected. Ctrl+click is a new mouse gesture; no CLI flags or existing keyboard shortcuts change. Opening a browser requires platform-specific behavior on macOS, Linux, and Windows, and terminal or remote-session handling of modifiers may vary. In-app file previews, editing by the viewer, automatic opening, and non-HTTP URL schemes are out of scope. The existing user-initiated external editor may modify files.
