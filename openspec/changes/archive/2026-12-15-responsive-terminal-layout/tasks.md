# Tasks

## 1. Responsive layout and navigation

- [x] 1.1 Make Auto select portrait at 84 columns or fewer and preserve the explicit modes, `v`, and zoom. Update the README and CLI help. Verify with table-driven resize and override tests at 84×24, 85×24, and 80×50.
- [x] 1.2 Add the compact section switcher and active list when a stacked navigation area cannot fit all four panel titles plus an active list row. Verify at 80×24 and 60×16 that list selection and the live preview remain visible, the selected row stays in view, and keyboard, mouse, and wheel controls use the visible geometry. Cover zoom and a resize below the reference sizes.

## 2. Compact status and detail

- [x] 2.1 Fit status segments and footer hints to the available terminal cells. Verify with a long styled repository name, simultaneous errors and conflicts, multiple sessions, Problems focus, and copy or error feedback. Check that the rendered session badge's click range matches the visible cells.
- [x] 2.2 Use shared geometry for the full and compact detail headers, tab bar, Problems rows, and viewport. Verify that narrowing and widening preserve the focused pane, list item, artifact, diff mode, and clamped scroll position. Exercise diagnostic chips, artifact overflow, wheel cycling, and text selection at their new positions.

## 3. Integration verification

- [x] 3.1 If `ttyd` is available, launch the built viewer through writable loopback `ttyd` with a temporary OpenSpec fixture. Open it at 1280×720 CSS pixels and confirm the initial layout matches the measured columns. Resize the terminal across 85 and 84 columns and down to 60×16. Verify that the current artifact stays selected, navigation and the preview stay visible, and the preview updates when the fixture changes on disk. Check the compact status, list switcher, artifact tabs, and Problems controls with the keyboard and mouse, then widen to confirm restoration of the side-by-side layout.
- [x] 3.2 Run `gofmt` on changed Go files, `go vet ./...`, and `go test -race ./...`. Review the diff against the OpenSpec scenarios and resolve any failures introduced by the change.
