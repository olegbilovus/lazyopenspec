# Spec Delta

## ADDED Requirements

### Requirement: Activate Markdown links
The Markdown preview SHALL visually distinguish links and activate a link on Ctrl+left-click when the terminal supplies the gesture. Ordinary clicks and drags SHALL retain their selection behavior.

#### Scenario: Open a relative file outside OpenSpec
- **WHEN** a user Ctrl+clicks a Markdown link to an existing local file outside `openspec`
- **THEN** the viewer resolves the target relative to the source Markdown file and opens it in the configured editor
- **AND** the current TUI document remains available after the editor exits

#### Scenario: Resolve a link in a linked worktree
- **WHEN** the displayed Markdown file belongs to a linked worktree and its relative file link is activated
- **THEN** the target is resolved from that file's directory in that worktree

#### Scenario: Open a website
- **WHEN** a user Ctrl+clicks an HTTP or HTTPS Markdown link
- **THEN** the viewer requests that the default browser on the machine running the viewer open that URL

#### Scenario: Select text containing a link
- **WHEN** the user drags across a link without Ctrl
- **THEN** the viewer selects text using the existing selection behavior and does not open the link

#### Scenario: Unavailable or unsupported target
- **WHEN** the target is missing, unsupported, or its editor or browser cannot be launched
- **THEN** the viewer reports the problem and remains usable

#### Scenario: Help describes the gesture
- **WHEN** the user opens Help
- **THEN** Help describes Ctrl+click for Markdown links and notes that terminal support varies
