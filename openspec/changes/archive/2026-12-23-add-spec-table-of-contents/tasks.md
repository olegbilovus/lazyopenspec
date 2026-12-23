# Tasks

## 1. Outline data

- [x] 1.1 Extract ordered requirements, scenarios, operation groups, and rename pairs with source identities from main and delta specs. Test duplicate names, fenced examples, malformed or empty files, and existing parser/count parity.
- [x] 1.2 Map entries to rendered heading positions. Test duplicate headings, inline formatting, Unicode, wrapping, and resize without exposing marker text.

## 2. Table and navigation

- [x] 2.1 Render an initially expanded table above eligible Markdown files with operation groups and a no-requirements state. Test main, delta, archive, historical Activity, linked worktrees, and views without a table.
- [x] 2.2 Implement per-file, per-session collapse state and mouse/keyboard navigation. Test `o`, Enter, Escape, scrolling, clicks, switching tabs and sessions, and a 60-by-16 terminal.
- [x] 2.3 Preserve reading position and selected entries across reloads, reflow, resize, and collapse changes. Test added and deleted headings and nearest surviving selection.
- [x] 2.4 Integrate table rows with content search, text selection and copy, Markdown links, and scroll memory. Test that generated entries do not leak into copied text or search results and jumps still target the correct document.

## 3. Documentation and verification

- [x] 3.1 Update Help, footer hints, and README with table controls. Verify the controls and compact layout through UI model tests.
- [x] 3.2 With writable loopback `ttyd` and Playwright MCP when available at 1280 by 720, open a spec, collapse and expand the table, jump to a scenario, switch to a delta, and edit the fixture to verify live updates. Report unavailable tools.
- [x] 3.3 Run `gofmt`, `go vet ./...`, and `go test -race ./...` and resolve failures.
