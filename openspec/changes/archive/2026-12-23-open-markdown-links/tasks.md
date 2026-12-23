# Tasks

## 1. Link rendering and activation

- [x] 1.1 Track Markdown link destinations at their rendered coordinates and add tests for inline and reference links, autolinks, repeated labels, wrapping, Unicode, scrolling, resize, and live changes.
- [x] 1.2 Route Ctrl+clicks on Markdown links to activation while preserving ordinary click and drag selection; verify with UI model tests including clicks outside links and diff views.

## 2. External targets and documentation

- [x] 2.1 Resolve local file links from the source artifact and launch the configured editor; verify with injected commands and tests for outside paths, linked worktrees, escaped names, missing targets and unsupported fragments.
- [x] 2.2 Launch HTTP(S) links using the platform browser opener without shell interpolation; test arguments, unsupported schemes and launch failures using an injected launcher.
- [x] 2.3 Update Help and README with Ctrl+click, terminal compatibility, and host-side browser behavior; verify help and existing selection tests.

## 3. Integration verification

- [ ] 3.1 With `ttyd` available, launch the viewer through writable loopback `ttyd` and Playwright MCP at 1280×720 using a fixture with an outside file, web link and wrapped link. Exercise Ctrl+click with safe test launchers and verify the selected target, unchanged ordinary drag selection, and visible failure for a missing file; record modifier limitations and test a native terminal if available.
- [x] 3.2 Run `gofmt`, `go vet ./...`, and `go test -race ./...`; report results and any unavailable integration checks.
