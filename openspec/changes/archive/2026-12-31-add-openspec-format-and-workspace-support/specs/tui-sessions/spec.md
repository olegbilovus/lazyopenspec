## ADDED Requirements

### Requirement: Workspace linked repository sessions
When an open session is an OpenSpec Workspace with `.openspec-workspace/view.yaml` `links` pointing to existing directories, the viewer SHALL register each linked repository (resolved via `FindRoot` and deduplicated) as an independent session in `x`, showing a `workspace` badge on the workspace row and the link name on linked repo rows. Closing a linked session with `d` SHALL prevent it from automatically re-opening while the viewer stays running.

#### Scenario: Workspace startup auto-loads linked repository sessions
- **WHEN** the user starts `lazyopenspec` in a workspace whose `.openspec-workspace/view.yaml` links `web` and `api` to two existing repository directories and `missing` to a non-existent path
- **THEN** the viewer opens the workspace as the active session and registers `web` and `api` as additional sessions in `x` while silently ignoring `missing`

#### Scenario: Closing a workspace-linked session via d keeps it closed
- **WHEN** a linked repository session was auto-loaded from a workspace and the user closes it with `d` in the `x` Session Switcher
- **THEN** that linked repository does not re-open automatically on subsequent polls
- **AND** manually re-adding its path via `a` in `x` opens it again
