## ADDED Requirements

### Requirement: Spec table of contents
The viewer SHALL display an expanded, generated table of contents above the Markdown body of a main spec or delta spec. It SHALL list requirements in document order with their scenarios indented beneath them. Delta entries SHALL be grouped under their added, modified, removed, or renamed operation. The table SHALL show only entries present in the active file.

#### Scenario: Main spec outline
- **WHEN** a main spec contains two requirements and each has scenarios
- **THEN** its table lists both requirements and their scenarios in document order above the Markdown body

#### Scenario: Delta operations
- **WHEN** a delta contains added, modified, removed, and renamed requirements
- **THEN** the table groups the entries by operation and identifies the source and destination of each rename

#### Scenario: No headings
- **WHEN** an eligible spec file has no recognized requirements
- **THEN** the viewer shows a table header with a no-requirements message and retains the document body

#### Scenario: Other views
- **WHEN** a user views a proposal, tasks file, config, Problems tab, or diff
- **THEN** the viewer does not add a spec table of contents to that view

### Requirement: Collapse and navigate the table
The table header SHALL have a clickable control that collapses or expands the entire table. Pressing `o` from an eligible preview SHALL focus the table header. In table focus, arrows or `j`/`k` SHALL move among visible controls, and Enter SHALL activate the selected header or entry. Clicking an entry or activating it by keyboard SHALL scroll to its corresponding rendered heading and focus the document. Escape SHALL leave table focus without changing the table state.

#### Scenario: Collapse and expand
- **WHEN** a user activates the table's expanded control
- **THEN** only the collapsed table header remains above the document
- **AND** activating it again restores all entries

#### Scenario: Jump to a scenario
- **WHEN** a user selects a scenario entry and activates it
- **THEN** the document scrolls to the corresponding scenario heading and the main pane has focus

#### Scenario: Accessible in a compact terminal
- **WHEN** a user opens an eligible spec in a 60-by-16 terminal
- **THEN** the table can be focused, scrolled, collapsed, and navigated with the keyboard while the document remains reachable

### Requirement: Preserve table state and document interactions
The viewer SHALL retain collapsed state separately per file and session while open, defaulting to expanded. Live edits SHALL refresh entries and preserve the focused entry when it still exists. Switching tabs SHALL show that file's table state. The table SHALL NOT change source files, copied document text, link activation, or content-search results.

#### Scenario: File changes while reading
- **WHEN** an agent adds a scenario to the active spec
- **THEN** the table updates after the next successful reload and preserves the user's reading position where possible

#### Scenario: Switch between spec tabs
- **WHEN** a user collapses the table on a main spec, opens a delta tab, and returns
- **THEN** the main spec's table is still collapsed and the delta has its own state

#### Scenario: Copy and search
- **WHEN** a user selects document text or searches repository content
- **THEN** generated table entries do not appear in copied document text or create duplicate content-search matches

### Requirement: Table controls are discoverable
Help and applicable footer hints SHALL describe the table shortcut and its navigation controls. When the active view has no table, the shortcut SHALL leave the current document and focus unchanged.

#### Scenario: Discover controls
- **WHEN** the user opens Help
- **THEN** Help explains how to focus, navigate, collapse, and leave the table of contents
