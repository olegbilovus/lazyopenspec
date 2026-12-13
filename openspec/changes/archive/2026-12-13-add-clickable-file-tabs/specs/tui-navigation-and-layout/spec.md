## MODIFIED Requirements

### Requirement: Artifact and pending-delta file tabs
The main pane SHALL present one tab per artifact, switchable via `[` and `]`, by left-clicking any visible file/delta tab or `‹`/`›` overflow arrow on the tab bar, by scrolling the mouse wheel over the tab bar, or by left-clicking present header chips (`✓ proposal`, `✓ design`, `✓ specs`, `✓ tasks`) or `Δ pending` change IDs on main specs. Clicking any header tab target SHALL focus the main pane, switch to the live tab, and preserve `d` diff mode.

#### Scenario: Viewing pending deltas from a main spec
- **WHEN** a user selects a main spec targeted by two active changes' delta specs and presses `]`
- **THEN** the main pane switches from `spec.md` to the first active change's `Δ <change-id>` delta tab

#### Scenario: Clicking a file or delta tab in the main pane tab bar
- **WHEN** a change with `proposal.md`, `tasks.md`, and `Δ auth` is shown and the user left-clicks `proposal.md` or `Δ auth` on the tab bar
- **THEN** the main pane switches immediately to that tab, focuses the main pane, and renders the clicked file

#### Scenario: Clicking status chips or pending delta names in the header
- **WHEN** the user left-clicks `✓ proposal` or `✓ specs` on a change header (or a change name under `Δ pending:` on a main spec header)
- **THEN** the main pane switches to `proposal.md`, the first/next delta tab, or that pending change's `Δ <change-id>` tab respectively
- **AND** clicking a missing `○` chip leaves the current tab unchanged

#### Scenario: Scrolling or clicking overflow arrows on the tab bar
- **WHEN** the user scrolls the mouse wheel over the tab bar or clicks a `‹`/`›` overflow arrow
- **THEN** the main pane cycles to the previous or next tab without scrolling the document viewport
