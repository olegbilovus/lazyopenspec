# Spec Delta

## MODIFIED Requirements

### Requirement: Compact status header and footer
At constrained widths, the header SHALL shorten the repository path to its name and drop lower-priority status fields to preserve repository identity, nonzero conflict/error counts, and the clickable session switcher. In an OpenSpec Workspace, the header SHALL indicate workspace mode (with the workspace name when space permits). The footer SHALL fit whole hints for the focused view and keep copy confirmation and error feedback visible when active.

#### Scenario: Narrow header with conflicts, errors, and multiple sessions
- **WHEN** a 60-column terminal shows a repository with a long path, conflicts, validation errors, and multiple sessions
- **THEN** the header shows the repository name or its shortened form, conflict and error counts, and a session indicator that opens the Session Switcher when clicked

#### Scenario: Shortening contextual hints
- **WHEN** the footer cannot fit the full hint set while the Problems tab has focus
- **THEN** it retains `? help` and `enter` to open the selected problem's file when both fit, and omits whole lower-priority hints

#### Scenario: Viewing an OpenSpec Workspace displays workspace status
- **WHEN** the active session is an OpenSpec Workspace named `platform`
- **THEN** the status header indicates workspace `platform` when space permits

### Requirement: Help overlay and keyboard hints
`?` SHALL open centered Help with bindings and a legend covering selection, copy, cancel, Problems, `BRK`, and `✓`/`○`/`◌` artifact readiness states. Help SHALL scroll with `j`/`k`/arrows/`g`/`G`/`ctrl+d`/`ctrl+u` or the wheel and close with `esc`, `?`, `q`, or an outside click. The footer SHALL show selection and Problems shortcuts where applicable and when they fit, prioritizing anchor, copy, and cancel hints during keyboard selection.

#### Scenario: Dismissing help overlay
- **WHEN** the user opens help with `?` and presses `esc`, `?`, `q`, or left-clicks outside the centered modal
- **THEN** the help modal closes without executing another navigation command

#### Scenario: Scrolling the help modal in a short terminal
- **WHEN** the user opens `?` Help in a short terminal where not all keybindings fit and presses `j` or scrolls the mouse wheel down
- **THEN** the help modal scrolls downward to reveal the remaining keybindings and legend while keeping the underlying UI visible around it

#### Scenario: Find the keyboard controls in a compact terminal
- **WHEN** the user opens Help at 60×16 and scrolls through the bindings
- **THEN** the shortcuts for document selection and opening Problems are readable

#### Scenario: Help legend documents breaking and artifact readiness indicators
- **WHEN** the user opens `?` Help
- **THEN** the legend describes `BRK` and the `✓` done, `○` ready, and `◌` blocked artifact chips

## REMOVED Requirements

### Requirement: Built-in color themes and live-preview Theme Picker
**Reason**: Extracted into the dedicated `tui-theming` specification so `tui-navigation-and-layout` focuses on panels, layout, navigation, and Help.
**Migration**: See `openspec/specs/tui-theming/spec.md` (`Built-in color themes and live-preview Theme Picker`).

### Requirement: Theme contrast and typographic hierarchy
**Reason**: Extracted into the dedicated `tui-theming` specification alongside theme definitions and Markdown palette styling.
**Migration**: See `openspec/specs/tui-theming/spec.md` (`Theme contrast and typographic hierarchy`).

### Requirement: Opt-in pure-black OLED background mode
**Reason**: Extracted into the dedicated `tui-theming` specification.
**Migration**: See `openspec/specs/tui-theming/spec.md` (`Opt-in pure-black OLED background mode`).

### Requirement: Workspace status header indicator and Help legend
**Reason**: Consolidated into `Compact status header and footer` and `Help overlay and keyboard hints` in this specification.
**Migration**: See `Compact status header and footer` and `Help overlay and keyboard hints` in `openspec/specs/tui-navigation-and-layout/spec.md`.
