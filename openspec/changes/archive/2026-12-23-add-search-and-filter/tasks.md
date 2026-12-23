# Tasks

## 1. List filters

- [x] 1.1 Add session-local filter input and filtered navigation for all four lists. Test matching, clearing, cancellation, sorting, empty lists, Activity groups, and selection across reloads.
- [x] 1.2 Render active filter queries and result counts in normal and compact layouts. Test panel switching, independent sessions, config ordering, and mouse navigation.

## 2. Repository content search

- [x] 2.1 Build cancellable search over rendered snapshot artifacts and linked-worktree sources. Test visible Markdown text, hidden link targets, config, archive, Unicode, match ordering, and stale asynchronous results.
- [x] 2.2 Add the search interface and result navigation. Test no matches, progress, keyboard input, session switching, filters, and source resolution.
- [x] 2.3 Open exact artifacts and highlight matches across wrapped rows. Test scrolling, resize, theme changes, selection and copy, link interactions, and disappearing results.
- [x] 2.4 Refresh search results on snapshot changes without disrupting search or Follow mode. Test new and removed matches, stable selection, and resuming Follow.

## 3. Documentation and integration

- [x] 3.1 Update Help, footer hints, and README for both shortcuts. Verify controls and feedback in a 60-by-16 layout.
- [x] 3.2 Use writable loopback `ttyd` and Playwright MCP when available at 1280 by 720 to filter a list, search a rendered Markdown link label, open and highlight a wrapped match, and edit a fixture to verify live results. Report unavailable tools.
- [x] 3.3 Run `gofmt`, `go vet ./...`, and `go test -race ./...` and resolve failures.
