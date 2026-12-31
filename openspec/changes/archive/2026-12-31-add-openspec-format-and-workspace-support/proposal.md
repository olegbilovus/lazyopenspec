# Proposal

## Why

`lazyopenspec` currently hardcodes the four `spec-driven` artifacts (`PDST`) with binary exists/missing chips, discards rich `.openspec.yaml` metadata (and hides `.openspec.yaml` from tabs), ignores proposal `# Change: <Title>` headings and `**BREAKING**` markers, and cannot discover or load multi-repo OpenSpec Workspaces (`.openspec-workspace/view.yaml`). Supporting the full OpenSpec 1.x/2.x on-disk format lets teams using custom workflow schemas, breaking-change annotations, initiatives, and multi-repo workspaces inspect their planning artifacts with full CLI parity.

## What Changes

- **Custom workflow schemas & artifact readiness graphs**: Resolve each change's effective schema (`.openspec.yaml schema` > `config.yaml schema` > default `workspace-planning` in workspaces or `spec-driven` in standard repos), load custom schema definitions from `<openspecDir>/schemas/<name>/schema.yaml` (or `.yml`) and `$XDG_DATA_HOME/openspec/schemas/<name>/schema.yaml` with built-in `spec-driven`/`workspace-planning` fallbacks, compute topological artifact build order and `done` / `ready` / `blocked` readiness states from `generates` and `requires`, and render schema-driven chips (`✓` done, `○` ready, `◌` blocked) in the change detail header and schema-aware status initials in list rows.
- **Full `.openspec.yaml` metadata & viewable YAML tab**: Parse `schema`, `created`, `goal`, `affected_areas`, and `initiative: {store, id}` from `.openspec.yaml` while preserving `Change.Artifacts` parity; surface `goal` as summary fallback when no `proposal.md` summary exists, show compact `areas` and `initiative` metadata in the change detail header when present, and expose `.openspec.yaml` as a read-only, YAML-highlighted, diffable (`d`/`D`), editable (`e`), and linkable tab in the main pane.
- **Proposal `# Change: <Title>` & `**BREAKING**` indicators**: Extract optional `# Change: <Title>` / `# <Title>` headings and `**BREAKING**` markers under `## What Changes` from `proposal.md`; display the distinct title and bold red `BREAKING` badge in the change detail header and a compact bold red `BRK` badge (left of artifact initials to preserve column alignment) on Changes and Archive rows.
- **OpenSpec Workspaces (`.openspec-workspace/view.yaml`)**: Update `FindRoot` so a workspace root containing `.openspec-workspace/view.yaml` wins whenever it is at least as deep as the nearest `openspec/` directory; load workspace trees directly from the workspace root (`changes/`, `specs/`, `schemas/`, `.openspec-workspace/view.yaml`, optional `config.yaml`/`config.yml`) without walking unrelated directories, support nested area specs (`specs/<area>/<cap>/spec.md`), show a workspace indicator in the header/Session Switcher, and automatically add existing linked repositories from `view.yaml` (`links`) as independent sessions in `x` (deduplicated and respecting manual session close via `d`).

## Capabilities

### New Capabilities

_(none)_

### Modified Capabilities

- `openspec-parsing`: Parse custom workflow schemas and artifact readiness graphs (`done`/`ready`/`blocked`), full `.openspec.yaml` metadata and raw metadata file, proposal `# Change: <Title>` and `**BREAKING**` markers, and OpenSpec Workspace trees (`.openspec-workspace/view.yaml`, root-level `changes/`, and area specs).
- `cli-and-root-discovery`: Discover OpenSpec Workspace roots (`.openspec-workspace/view.yaml` winning at equal or greater depth than `openspec/`) and auto-register existing linked workspace repositories as sessions.
- `tui-document-viewing`: Render schema-driven artifact readiness chips (`✓` done, `○` ready, `◌` blocked), expose `.openspec.yaml` as a viewable/diffable YAML tab, display proposal title, `BREAKING` badge, `goal` fallback, `areas`, and `initiative` metadata in the change header, and view workspace `view.yaml` in `Specs`.
- `tui-navigation-and-layout`: Render schema-aware list row indicators and `BRK` breaking badges on Changes/Archive rows, show workspace context in the status header, and update the `?` Help legend.
- `tui-sessions`: Auto-load existing linked repositories declared in a workspace's `.openspec-workspace/view.yaml` as sessions in `x`, respecting manual removal via `d`.

## Impact

- **Keyboard shortcuts**: No new shortcuts added and no existing bindings changed. All existing tab cycling (`[`/`]`), diff (`d`/`D`), editor (`e`), link (`L`), and Session Switcher (`x`/`a`/`d`) controls apply seamlessly to `.openspec.yaml`, custom schema artifacts, and workspace-linked sessions.
- **CLI flags**: None added or changed.
- **Cross-platform behavior (macOS, Linux, Windows)**:
  - Workspace link paths in `view.yaml` (relative or absolute, `/` or `\` separators) normalize via `filepath.FromSlash`, `filepath.Clean`, and `EvalSymlinks`, with Windows case-insensitive deduplication via `normRootKey`/`samePath`.
  - User schema lookup honors `XDG_DATA_HOME` with `~/.local/share/openspec/schemas` fallback across macOS, Linux, and Windows while continuing to skip global app-data directories during upward root discovery.
  - All YAML metadata parsing (`schema.yaml`, `.openspec.yaml`, `view.yaml`) handles CRLF and LF cleanly without adding external dependencies or spawning processes.
- **Out of scope**:
  - Mutating or writing `schema.yaml`, `.openspec.yaml`, or `.openspec-workspace/view.yaml`, or shelling out to the `openspec` CLI (strictly preserving the read-only, zero-CLI viewer model).
  - Loading external context stores (`~/.local/share/openspec/context-stores/`) or full initiative document trees beyond displaying a change's `.openspec.yaml` `initiative: {store, id}` reference.
  - Generating templates or validating custom schema template files.
- **Affected code & docs**: `main.go`, `internal/spec/` (`model.go`, `load.go`, `parse.go`, `inventory.go`, `fingerprint.go`, `file_loader.go`, new schema/workspace/YAML metadata helpers and tests), `internal/ui/` (`mainpane.go`, `mainpane_header.go`, `render_list.go`, `render_list_meta.go`, `render_status.go`, `render_help.go`, `conflicts.go`, `problems.go`, `session.go`, `model.go`, `markdown_links.go`, and tests), `README.md`, and `docs/fork-changes.md`.
